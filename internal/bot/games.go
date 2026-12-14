package bot

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/vit-ui/self-tracker/internal/config"
	"github.com/vit-ui/self-tracker/internal/money"
	"github.com/vit-ui/self-tracker/internal/parsers"
	"github.com/vit-ui/self-tracker/internal/storage"
)

type gameFilter struct {
	window
	kind, outcome, stake, id string
	count                    int
	buyInCents               *money.Cents
	compare                  bool
}

func parseGames(args string, now time.Time, stats bool) (gameFilter, bool) {
	var f gameFilter
	fields := strings.Fields(strings.ToLower(args))
	for i := 0; i < len(fields); i++ {
		word := fields[i]
		switch word {
		case "cash", "spins", "mtt":
			if f.kind != "" {
				return f, false
			}
			f.kind = word
		case "wins", "losses", "even":
			if f.outcome != "" {
				return f, false
			}
			f.outcome = word
		case "compare":
			if !stats || f.compare {
				return f, false
			}
			f.compare = true
		case "id", "stake", "buyin", "last":
			i++
			if i >= len(fields) {
				return f, false
			}
			value := fields[i]
			switch word {
			case "id":
				if stats || len(fields) != 2 || strings.Trim(value, "0123456789") != "" {
					return f, false
				}
				f.id = value
			case "stake":
				if f.stake != "" || !strings.HasPrefix(value, "nl") {
					return f, false
				}
				if _, err := parsePositiveInt(value[2:]); err != nil {
					return f, false
				}
				f.stake = strings.ToUpper(value)
			case "buyin":
				amountCents, err := money.Parse(commaAsDecimal(value))
				if f.buyInCents != nil || err != nil || amountCents < 0 {
					return f, false
				}
				f.buyInCents = &amountCents
			case "last":
				n, err := parsePositiveInt(value)
				if !stats || err != nil || f.count != 0 {
					return f, false
				}
				f.count = n
			}
		default:
			if n, err := parsePositiveInt(word); err == nil {
				if stats || f.count != 0 {
					return f, false
				}
				f.count = n
				continue
			}
			if f.period != "" {
				return f, false
			}
			if strings.Contains(word, "-") && i+1 < len(fields) {
				i++
				word += " " + fields[i]
			}
			var ok bool
			f.window, ok = periodWindow(word, now)
			if !ok {
				return f, false
			}
		}
	}
	if f.stake != "" && (f.buyInCents != nil || f.kind != "" && f.kind != "cash") || f.buyInCents != nil && f.kind == "cash" || f.compare && f.count == 0 && f.from.IsZero() {
		return f, false
	}
	if !stats && f.period == "" && f.count == 0 {
		f.count = 1
	}
	return f, true
}

func (f gameFilter) args() string {
	words := []string{f.kind, f.period, f.outcome}
	if f.stake != "" {
		words = append(words, "stake", f.stake)
	}
	if f.buyInCents != nil {
		words = append(words, "buyin", f.buyInCents.String())
	}
	if f.count > 0 {
		words = append(words, "last", strconv.Itoa(f.count))
	}
	if f.compare {
		words = append(words, "compare")
	}
	return strings.Join(strings.Fields(strings.Join(words, " ")), " ")
}

type game struct {
	date       time.Time
	kind, id   string
	netCents   money.Cents
	cash       *storage.CashSessionRecord
	tournament *storage.TournamentRecord
}

func (f gameFilter) matches(g game) bool {
	if f.kind != "" && f.kind != g.kind || f.id != "" && (g.tournament == nil || f.id != g.id) || f.stake != "" && (g.cash == nil || g.cash.Stake != f.stake) || f.buyInCents != nil && (g.tournament == nil || g.tournament.BuyInCents != *f.buyInCents) {
		return false
	}
	return f.outcome == "" || f.outcome == "wins" && g.netCents > 0 || f.outcome == "losses" && g.netCents < 0 || f.outcome == "even" && g.netCents == 0
}

func (f gameFilter) selectGames(store storage.Store) (current, previous []game, err error) {
	var matches []game
	if f.id == "" && f.buyInCents == nil && (f.kind == "" || f.kind == "cash") {
		rows, e := store.GetAllCashSessions()
		if e != nil {
			return nil, nil, e
		}
		for i, c := range rows {
			g := game{c.Date, "cash", c.SessionID, c.NetCents, &rows[i], nil}
			if f.matches(g) {
				matches = append(matches, g)
			}
		}
	}
	if f.stake == "" && f.kind != "cash" {
		rows, e := store.GetAllTournaments()
		if e != nil {
			return nil, nil, e
		}
		for i, t := range rows {
			if t.Date.IsZero() || t.FinishPos <= 0 {
				continue
			}
			kind := "mtt"
			if t.BaseType() == "spingo" {
				kind = "spins"
			}
			g := game{t.Date, kind, t.TournamentID, t.NetCents, nil, &rows[i]}
			if f.matches(g) {
				matches = append(matches, g)
			}
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		a, z := matches[i], matches[j]
		if a.date.Equal(z.date) {
			if a.kind == z.kind {
				return a.id > z.id
			}
			return a.kind > z.kind
		}
		return a.date.After(z.date)
	})
	prev := f.previous()
	for _, g := range matches {
		if f.contains(g.date) {
			if f.count == 0 || len(current) < f.count {
				current = append(current, g)
			} else if f.compare && len(previous) < f.count {
				previous = append(previous, g)
			}
		} else if f.compare && f.count == 0 && prev.contains(g.date) {
			previous = append(previous, g)
		}
	}
	return
}

func (g game) label() string {
	if g.cash != nil {
		return fmt.Sprintf("Cash · %s · %d hands", g.cash.Stake, g.cash.Hands)
	}
	name := "MTT"
	if g.kind == "spins" {
		name = "Spin & Go"
	}
	t := g.tournament
	if t.Type != t.BaseType() {
		name += " KO"
	}
	return fmt.Sprintf("%s · $%s · %s", name, t.BuyInCents, TournamentFinishText(t.Tournament))
}

func (g game) detail() string {
	text := g.label() + "\n" + g.date.Format("02 Jan 2006 · 15:04")
	if c := g.cash; c != nil {
		text += fmt.Sprintf("\nDuration · %d min\nBB/100 · %.1f\nVPIP · %s\nPFR · %s", c.DurationMin, c.BB100, formatPercent(c.VPIP), formatPercent(c.PFR))
	} else {
		t := g.tournament
		source := "Official summary"
		if t.ResultSource == parsers.TournamentSourceConfirmed {
			source = "Manually confirmed"
		} else if t.Recovered() {
			source = "Hand history"
		}
		text += fmt.Sprintf("\nTournament #%s · %s\nTotal entry cost · $%s\nCash prize · $%s\nBounties · $%s\nTotal winnings · $%s", g.id, source, t.BuyInCents, t.PrizeWonCents-t.BountyWonCents, t.BountyWonCents, t.PrizeWonCents)
		if g.kind == "spins" {
			text += "\nPrize pool · " + SpinGoPrizePoolText(t.Tournament)
		}
		if t.Hands != nil {
			text += fmt.Sprintf("\nHands · %d", *t.Hands)
		}
		text += "\nVPIP · " + formatPercentPtr(t.VPIP) + "\nPFR · " + formatPercentPtr(t.PFR)
	}
	return text + "\nNet · " + FormatSignedUSD(g.netCents)
}

func averageCents(totalCents money.Cents, n int) money.Cents {
	divisor := money.Cents(n)
	valueCents := totalCents / divisor
	switch {
	case totalCents%divisor > 0:
		return valueCents + 1
	case totalCents%divisor < 0:
		return valueCents - 1
	}
	return valueCents
}

func summary(games []game, full bool) string {
	if len(games) == 0 {
		return "No matching games."
	}
	var netCents, bestCents, worstCents, bountyCents, costCents money.Cents
	bestCents, worstCents = games[0].netCents, games[0].netCents
	var wins, losses, paid, known int
	var cash []parsers.CashSession
	var tours []parsers.Tournament
	for _, g := range games {
		var err error
		netCents, err = money.Add(netCents, g.netCents)
		if err != nil {
			return "Total exceeds the supported range."
		}
		bestCents = max(bestCents, g.netCents)
		worstCents = min(worstCents, g.netCents)
		if g.netCents > 0 {
			wins++
		} else if g.netCents < 0 {
			losses++
		}
		if !full {
			continue
		}
		if g.cash != nil {
			cash = append(cash, g.cash.CashSession)
			continue
		}
		t := g.tournament
		tours = append(tours, t.Tournament)
		bountyCents, err = money.Add(bountyCents, t.BountyWonCents)
		if err != nil {
			return "Bounties exceed the supported range."
		}
		costCents, err = money.Add(costCents, t.BuyInCents)
		if err != nil {
			return "Buy-ins exceed the supported range."
		}
		if t.PrizePoolDescription == "" {
			known++
			if t.PrizeWonCents > t.BountyWonCents {
				paid++
			}
		}
	}
	n := len(games)
	text := fmt.Sprintf("%d games · Net %s\n%d wins · %d losses · %d even", n, FormatSignedUSD(netCents), wins, losses, n-wins-losses)
	if !full {
		return text
	}
	text += fmt.Sprintf("\nWin rate %.1f%% · Average %s\nBest %s · Worst %s", 100*float64(wins)/float64(n), FormatSignedUSD(averageCents(netCents, n)), FormatSignedUSD(bestCents), FormatSignedUSD(worstCents))
	if len(cash) > 0 {
		bb, v, p := weightedCashAverages(cash)
		hands := 0
		for _, c := range cash {
			hands += c.Hands
		}
		text += fmt.Sprintf("\nCash · %d games · %d hands\nBB/100 %.1f · VPIP %s · PFR %s", len(cash), hands, bb, formatPercent(v), formatPercent(p))
	}
	if len(tours) > 0 {
		itm := "unavailable"
		if known > 0 {
			itm = fmt.Sprintf("%.1f%% (%d/%d)", 100*float64(paid)/float64(known), paid, known)
		}
		text += fmt.Sprintf("\nTournaments · %d · ITM %s\nAverage buy-in $%s · Bounties $%s", len(tours), itm, averageCents(costCents, len(tours)), bountyCents)
		for _, kind := range []string{"spingo", "mtt"} {
			var group []parsers.Tournament
			var cost, tracked bool
			var totalCents money.Cents
			var finishes float64
			var fields int
			for _, t := range tours {
				if t.BaseType() == kind {
					group = append(group, t)
					totalCents += t.NetCents
					cost = cost || t.BuyInCents > 0
					tracked = tracked || t.Hands != nil && *t.Hands > 0 && t.VPIP != nil && t.PFR != nil
					if t.TotalPlayers > 0 {
						finishes += 100 * float64(t.FinishPos) / float64(t.TotalPlayers)
						fields++
					}
				}
			}
			if len(group) == 0 {
				continue
			}
			label := "MTT"
			if kind == "spingo" {
				label = "Spin & Go"
			}
			text += fmt.Sprintf("\n%s · %d · %s", label, len(group), FormatSignedUSD(totalCents))
			if cost {
				text += " · ROI " + formatSignedPercent(roi(group, kind))
			} else {
				text += " · ROI unavailable"
			}
			if tracked {
				v, p := weightedTournamentAverages(group)
				text += "\nVPIP " + formatPercent(v) + " · PFR " + formatPercent(p)
			}
			if fields > 0 && kind == "mtt" {
				text += fmt.Sprintf("\nAverage finish · %.1f%% of field", finishes/float64(fields))
			}
		}
	}
	return text
}

func (b *Bot) gamesCommand(chat int64, args string, stats bool) {
	if stats && strings.TrimSpace(args) == "" {
		cfg, err := config.LoadConfig(b.configPath)
		if err != nil {
			send(b.tg, chat, "Could not load statistics preferences.")
			return
		}
		args = cfg.StatsDefault
	}
	f, ok := parseGames(args, b.now(), stats)
	if !ok {
		cmd := "games"
		if stats {
			cmd = "stats"
		}
		send(b.tg, chat, "Invalid or conflicting filters. See /help "+cmd)
		return
	}
	b.renderGames(chat, 0, f, stats)
}

func (b *Bot) renderGames(chat int64, id int, f gameFilter, stats bool) {
	games, prev, err := f.selectGames(b.store)
	if err != nil {
		send(b.tg, chat, "Could not load game history. Check /storage.")
		return
	}
	if stats {
		title := f.args()
		if title == "" {
			title = "all games · all time"
		}
		text := "📊 Statistics · " + title + "\n" + summary(games, true)
		if f.compare {
			text += "\n\nPrevious selection\n" + summary(prev, true)
		}
		rows := buttons{pair("All games", "any", "Cash", "cash", "Spins", "spins", "MTT", "mtt"), pair("Today", "today", "7 days", "week", "Month", "month", "All time", "all"), pair("Wins", "wins", "Losses", "losses", "Even", "even", "All results", "both"), pair("Last 10", "10", "Last 50", "50", "Last 100", "100"), pair("Results graph", "graph", "Bankroll graph", "balance"), pair("Save as default", "save", "Reset defaults", "reset"), pair("Help", "help", "Done", "done")}
		if f.count > 0 || !f.from.IsZero() {
			rows = append(rows, menuRow("Toggle comparison", "compare"))
		}
		b.panel(chat, id, text, rows, true, func(id int, d string) {
			switch d {
			case "save", "reset":
				if d == "reset" {
					f = gameFilter{}
				}
				_, err := config.UpdateConfig(b.configPath, func(c *config.Config) error { c.StatsDefault = f.args(); return nil })
				if err != nil {
					send(b.tg, chat, "Could not save preferences.")
					return
				}
				send(b.tg, chat, "Statistics defaults updated.")
				if d == "save" {
					return
				}
			case "help":
				send(b.tg, chat, helpText("stats"))
				return
			case "graph", "balance":
				b.graph(chat, games, f.window, d == "balance")
				return
			case "cash", "spins", "mtt", "any":
				f.kind = d
				if d == "any" {
					f.kind = ""
				}
				f.stake = ""
				f.buyInCents = nil
			case "wins", "losses", "even", "both":
				f.outcome = d
				if d == "both" {
					f.outcome = ""
				}
			case "compare":
				f.compare = !f.compare
			case "10", "50", "100":
				f.count, _ = strconv.Atoi(d)
				f.window = window{}
			default:
				f.window, _ = periodWindow(d, b.now())
				f.count = 0
				if d == "all" {
					f.compare = false
				}
			}
			b.renderGames(chat, id, f, true)
		})
		return
	}
	if len(games) == 0 {
		send(b.tg, chat, "No matching games.")
		return
	}
	b.gamePage(chat, id, games, 0, len(games) == 1)
}

func (b *Bot) gamePage(chat int64, id int, games []game, index int, detail bool) {
	var rows buttons
	var text string
	start := index / 5 * 5
	step := 5
	if detail {
		step = 1
		start = index
		text = games[index].detail()
		if balanceCents, err := b.store.GetCurrentBankroll(); err == nil {
			text += "\nCurrent bankroll · $" + balanceCents.String()
		}
		if t := games[index].tournament; t != nil && t.ResultSource == parsers.TournamentSourceConfirmed {
			rows = append(rows, menuRow("Edit result", "edit"))
		}
		if len(games) > 1 {
			rows = append(rows, menuRow("Back to list", "list"))
		}
	} else {
		text = summary(games, false) + "\n"
		var choices []string
		for i := start; i < min(start+5, len(games)); i++ {
			g := games[i]
			label := strconv.Itoa(i + 1)
			marker := "⚪"
			if g.netCents > 0 {
				marker = "🟢"
			} else if g.netCents < 0 {
				marker = "🔴"
			}
			text += "\n" + label + " " + marker + " " + g.date.Format("02 Jan 15:04") + " · " + g.label() + " · " + FormatSignedUSD(g.netCents)
			choices = append(choices, label, label)
		}
		rows = append(rows, pair(choices...))
	}
	if start > 0 {
		rows = append(rows, menuRow("Previous", "prev"))
	}
	if start+step < len(games) {
		rows = append(rows, menuRow("Next", "next"))
	}
	b.panel(chat, id, text, append(rows, menuRow("Done", "done")), true, func(id int, d string) {
		switch d {
		case "edit":
			b.editRecord(chat, nil, games[index].tournament)
			return
		case "list":
			detail = false
		case "prev":
			index = start - step
		case "next":
			index = start + step
		default:
			n, _ := strconv.Atoi(d)
			index = n - 1
			detail = true
		}
		b.gamePage(chat, id, games, index, detail)
	})
}
