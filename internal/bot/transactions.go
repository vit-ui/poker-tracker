package bot

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/vit-ui/self-tracker/internal/money"
	"github.com/vit-ui/self-tracker/internal/parsers"
	"github.com/vit-ui/self-tracker/internal/sheets"
	"github.com/vit-ui/self-tracker/internal/storage"
)

func transactionPages(entries []storage.LedgerEntry, period string, history bool) ([]string, error) {
	totals := map[string]money.Cents{}
	var movements []storage.LedgerEntry
	for _, entry := range entries {
		switch entry.Type {
		case "deposit", "withdrawal", "reward":
		default:
			continue
		}
		total, err := money.Add(totals[entry.Type], entry.AmountCents)
		if err != nil {
			return nil, fmt.Errorf("summing %s: %w", entry.Type, err)
		}
		totals[entry.Type] = total
		movements = append(movements, entry)
	}
	netCents, err := money.Add(totals["deposit"], totals["withdrawal"])
	if err != nil {
		return nil, err
	}
	netCents, err = money.Add(netCents, totals["reward"])
	if err != nil {
		return nil, err
	}
	header := fmt.Sprintf("Transactions (%s)\nDeposits: %s\nWithdrawals: %s\nRewards: %s\nNet bankroll change: %s", period, FormatSignedUSD(totals["deposit"]), FormatSignedUSD(totals["withdrawal"]), FormatSignedUSD(totals["reward"]), FormatSignedUSD(netCents))
	if !history {
		return []string{header}, nil
	}
	sort.SliceStable(movements, func(i, j int) bool { return movements[i].Date.Before(movements[j].Date) })
	var bodies []string
	body := ""
	count := 0
	for i := len(movements) - 1; i >= 0; i-- {
		entry := movements[i]
		line := fmt.Sprintf("\n%d. %s · %s · %s", count%10+1, entry.Date.Format("2006-01-02 15:04"), entry.Type, FormatSignedUSD(entry.AmountCents))
		if entry.Note != "" {
			line += " · " + strings.Join(strings.Fields(entry.Note), " ")
		}
		if count == 10 {
			bodies = append(bodies, body)
			body = ""
			count = 0
		}
		body += line
		count++
	}
	if body == "" && len(bodies) == 0 {
		body = "\nNo transactions in this period."
	}
	if body != "" {
		bodies = append(bodies, body)
	}
	pages := make([]string, len(bodies))
	for i, body := range bodies {
		pages[i] = fmt.Sprintf("%s\nHistory · page %d/%d\n%s", header, i+1, len(bodies), body)
	}
	return pages, nil
}

func parseTransactionsArgs(args string, now time.Time) (history bool, w window, kind string, count int, valid bool) {
	fields := strings.Fields(strings.ToLower(args))
	history = len(fields) > 0 && fields[0] == "history"
	if history {
		fields = fields[1:]
	}
	var dates []string

	for _, field := range fields {
		if k := map[string]string{"deposits": "deposit", "withdrawals": "withdrawal", "rewards": "reward"}[field]; k != "" && kind == "" {
			kind = k
			continue
		}
		if n, e := parsePositiveInt(field); e == nil && count == 0 && history {
			count = n
			continue
		}
		dates = append(dates, field)
	}
	period := strings.Join(dates, " ")
	if period == "" {
		period = "all"
	}
	w, valid = periodWindow(period, now)
	return
}

func (b *Bot) handleTransactionsCommand(chat int64, args string) {
	history, w, kind, count, valid := parseTransactionsArgs(args, b.now())
	period := w.period
	if !valid {
		send(b.tg, chat, "Invalid filters. See /help transactions.")
		return
	}
	b.queueOperation(func(store storage.Store) storage.OperationResult {
		rows, err := store.GetLedgerEntriesSince(w.from)
		return storage.OperationResult{Err: err, Snapshot: &storage.Snapshot{Ledger: rows}}
	}, func(result storage.OperationResult) {
		if result.Err != nil {
			send(b.tg, chat, "Could not read transactions. Check /storage.")
			return
		}
		var entries []storage.LedgerEntry
		for _, e := range result.Snapshot.Ledger {
			if (e.Type == "reward" || e.Type == "deposit" || e.Type == "withdrawal") && w.contains(e.Date) && (kind == "" || kind == e.Type) {
				entries = append(entries, e)
			}
		}
		sort.SliceStable(entries, func(i, j int) bool { return entries[i].Date.Before(entries[j].Date) })
		if count > 0 && count < len(entries) {
			entries = entries[len(entries)-count:]
		}
		if kind != "" {
			period += " · " + kind
		}
		if count > 0 {
			period += fmt.Sprintf(" · last %d", count)
		}
		b.movementPage(chat, 0, entries, period, history, 0)
	})
}

func (b *Bot) movementPage(chat int64, id int, entries []storage.LedgerEntry, period string, history bool, page int) {
	pages, err := transactionPages(entries, period, history)
	if err != nil {
		send(b.tg, chat, "Could not total these movements.")
		return
	}
	var rows buttons
	if history {
		var labels []string
		for i := page * 10; i < min(len(entries), page*10+10); i++ {
			if entries[len(entries)-1-i].SessionID != "" {
				labels = append(labels, fmt.Sprintf("Edit %d", i%10+1), strconv.Itoa(i))
			}
			if len(labels) == 10 {
				rows = append(rows, pair(labels...))
				labels = nil
			}
		}
		if len(labels) > 0 {
			rows = append(rows, pair(labels...))
		}
		if page > 0 {
			rows = append(rows, menuRow("Previous", "prev"))
		}
		if page+1 < len(pages) {
			rows = append(rows, menuRow("Next", "next"))
		}
	} else {
		rows = append(rows, menuRow("History", "history"))
	}
	rows = append(rows, pair("Today", "today", "7 days", "week", "Month", "month", "All time", "all"), menuRow("Done", "done"))
	b.panel(chat, id, pages[page], rows, true, func(id int, d string) {
		switch d {
		case "prev":
			page--
		case "next":
			page++
		case "history":
			history = true
		case "today", "week", "month", "all":
			b.closeMenu(chat, id)
			if history {
				d = "history " + d
			}
			b.handleTransactionsCommand(chat, d)
			return
		default:
			i, _ := strconv.Atoi(d)
			b.editRecord(chat, &entries[len(entries)-1-i], nil)
			return
		}
		b.movementPage(chat, id, entries, period, history, page)
	})
}

func (b *Bot) bankroll(chat int64, args string) {
	var end time.Time
	args = strings.TrimSpace(args)
	if args != "" {
		date, err := time.Parse(time.DateOnly, args)
		if err == nil {
			end = date.AddDate(0, 0, 1)
		} else {
			date, err = time.Parse("2006-01", args)
			if err != nil {
				send(b.tg, chat, "Use /bankroll, /bankroll YYYY-MM or /bankroll YYYY-MM-DD.")
				return
			}
			end = date.AddDate(0, 1, 0)
		}
	}
	entries, err := b.store.GetLedgerEntriesSince(time.Time{})
	if err != nil {
		send(b.tg, chat, "Could not read the bankroll ledger.")
		return
	}
	var balanceCents, netCents money.Cents
	var included []storage.LedgerEntry
	for _, e := range entries {
		if !end.IsZero() && !e.Date.Before(end) {
			continue
		}
		balanceCents, err = money.Add(balanceCents, e.AmountCents)
		if err == nil && e.IsPokerResult() {
			netCents, err = money.Add(netCents, e.AmountCents)
		}
		if err != nil {
			send(b.tg, chat, "Balance exceeds the supported range.")
			return
		}
		included = append(included, e)
	}
	pages, err := transactionPages(included, "through "+args, false)
	if err != nil {
		send(b.tg, chat, "Could not total transactions.")
		return
	}
	if args == "" {
		args = "now"
	}
	send(b.tg, chat, fmt.Sprintf("Bankroll · %s · $%s\nGame results · %s\n%s", args, balanceCents, FormatSignedUSD(netCents), strings.SplitN(pages[0], "\n", 2)[1]))
}

func (b *Bot) editRecord(chat int64, m *storage.LedgerEntry, t *storage.TournamentRecord) {
	var prompt string
	if m != nil {
		prompt = fmt.Sprintf("%s · %s · %s\n%s\nEnter a positive USD amount and optional replacement note. Omit the note to clear it.", m.Date.Format(time.DateTime), m.Type, FormatSignedUSD(m.AmountCents), m.Note)
	} else {
		prompt = fmt.Sprintf("Tournament #%s\nEnter cash prize and total cost separated by a space. Exclude the $%s in automatic bounties. Include re-entries in cost.", t.TournamentID, t.BountyWonCents)
	}
	id := b.panel(chat, 0, prompt, buttons{menuRow("Cancel", "done")}, false, func(int, string) {})
	if id == 0 {
		return
	}
	b.reset()
	b.flow = "input"
	b.field = "edit"
	b.menuMessageID = id
	b.menus[menuKey{chat, id}].input = func(reply string) {
		fields := strings.Fields(reply)
		if len(fields) == 0 {
			return
		}
		amountCents, err := money.Parse(commaAsDecimal(fields[0]))
		if err != nil || amountCents < 0 {
			send(b.tg, chat, "Enter a valid USD amount.")
			return
		}
		var beforeCents, afterCents money.Cents
		var changed parsers.Tournament
		var note, preview string
		if m != nil {
			note = strings.Join(fields[1:], " ")
			if len([]rune(note)) > 160 || amountCents == 0 {
				send(b.tg, chat, "Use a positive amount and at most 160 characters for the note.")
				return
			}
			if m.Type == "withdrawal" {
				amountCents = -amountCents
			}
			beforeCents, afterCents = m.AmountCents, amountCents
			preview = fmt.Sprintf("%s · %s\n%s → %s\nNote · %q → %q", m.Date.Format(time.DateTime), m.Type, FormatSignedUSD(beforeCents), FormatSignedUSD(afterCents), m.Note, note)
		} else {
			if len(fields) != 2 {
				send(b.tg, chat, prompt)
				return
			}
			costCents, e := money.Parse(commaAsDecimal(fields[1]))
			if e != nil || costCents < 0 {
				send(b.tg, chat, prompt)
				return
			}
			changed = t.Tournament
			changed.ResultSource = parsers.TournamentSourceConfirmed
			changed.BuyInCents = costCents
			changed.NetCents = amountCents - costCents
			beforeCents = t.NetCents
			afterCents, _, err = storage.FoldBountyIntoNet(changed.NetCents, t.BountyWonCents, costCents)
			preview = fmt.Sprintf("Tournament #%s\nPrize $%s → $%s\nCost $%s → $%s\nBounties $%s unchanged\nNet %s → %s", t.TournamentID, t.PrizeWonCents-t.BountyWonCents, amountCents, t.BuyInCents, costCents, t.BountyWonCents, FormatSignedUSD(beforeCents), FormatSignedUSD(afterCents))
		}
		if err != nil {
			send(b.tg, chat, "Result exceeds the supported range.")
			return
		}
		deltaCents, err := money.Subtract(afterCents, beforeCents)
		if err != nil {
			send(b.tg, chat, "Change exceeds the supported range.")
			return
		}
		balanceCents, err := b.store.GetCurrentBankroll()
		if err != nil {
			send(b.tg, chat, "Could not read the current balance.")
			return
		}
		newBalanceCents, err := money.Add(balanceCents, deltaCents)
		if err != nil {
			send(b.tg, chat, "Balance exceeds the supported range.")
			return
		}
		b.reset()
		preview += fmt.Sprintf("\nChange %s\nBankroll $%s → $%s", FormatSignedUSD(deltaCents), balanceCents, newBalanceCents)
		b.panel(chat, id, preview, buttons{pair("Confirm edit", "confirm", "Cancel", "done")}, false, func(id int, _ string) {
			b.closeMenu(chat, id)
			b.queueOperation(func(store storage.Store) storage.OperationResult {
				if c, ok := store.(*sheets.Client); ok && c.PendingWrites() > 0 {
					return storage.OperationResult{Err: fmt.Errorf("wait for Sheets to sync")}
				}
				currentCents, e := store.GetCurrentBankroll()
				if e != nil || currentCents != balanceCents {
					return storage.OperationResult{Err: fmt.Errorf("refresh the balance and try again")}
				}
				if m != nil {
					return storage.OperationResult{Err: store.CorrectMovement(*m, afterCents, note)}
				}
				current, found, e := store.GetTournamentByID(t.TournamentID)
				if e != nil || !found || !current.Recovered() || current.ResultSource != t.ResultSource || current.ResultHandID != t.ResultHandID || current.NetCents != t.NetCents || current.BuyInCents != t.BuyInCents {
					return storage.OperationResult{Err: fmt.Errorf("refresh the tournament and try again")}
				}
				_, e = store.AppendTournament(changed)
				return storage.OperationResult{Err: e}
			}, func(r storage.OperationResult) {
				if r.Err != nil {
					send(b.tg, chat, "Correction unconfirmed. Check history and /storage before retrying. "+r.Err.Error())
					return
				}
				send(b.tg, chat, "✅ Correction recorded\n"+preview)
			})
		})
	}
}
