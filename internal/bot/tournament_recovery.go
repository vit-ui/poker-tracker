package bot

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/vit-ui/self-tracker/internal/config"
	"github.com/vit-ui/self-tracker/internal/money"
	"github.com/vit-ui/self-tracker/internal/parsers"
	"github.com/vit-ui/self-tracker/internal/storage"
)

func TournamentFinishText(t parsers.Tournament) string {
	if t.TotalPlayers == 0 {
		return Ordinal(t.FinishPos)
	}
	return fmt.Sprintf("%s / %d", Ordinal(t.FinishPos), t.TotalPlayers)
}

func (b *Bot) sendScanReport(text string) {
	text += "\n" + b.now().Format("2006-01-02 15:04")
	if _, err := config.UpdateConfig(b.configPath, func(c *config.Config) error { c.LastScan = text; return nil }); err != nil {
		slog.Error("saving scan report", "err", err)
	}
	b.displayScanReport(text)
}

func (b *Bot) displayScanReport(text string) {
	if !strings.Contains(text, "\n"+storage.ScanReviewLabel+" (") {
		b.sendMessage(text)
		return
	}
	b.sendMessageWithKeyboard(text, tgbotapi.NewInlineKeyboardMarkup(menuRow(storage.ScanReviewLabel, "missing_results")))
}

func (b *Bot) sendMissingResult(entry config.PendingTournament) {
	t := entry.Tournament
	finish := entry.Recovery
	text := fmt.Sprintf("Tournament #%s · %s\nFinish %s", t.TournamentID, t.Date.Format("2006-01-02 15:04"), TournamentFinishText(t))
	if finish.PayoutCents != nil {
		text += fmt.Sprintf("\nCash payout $%s", *finish.PayoutCents)
	}
	if finish.TotalCostCents != nil {
		text += fmt.Sprintf("\nTotal cash entry cost $%s", *finish.TotalCostCents)
	} else if finish.EntryCents != nil {
		text += fmt.Sprintf("\nListed price per entry $%s", *finish.EntryCents)
	}
	b.sendMessageWithKeyboard(text+bountyText(entry), tgbotapi.NewInlineKeyboardMarkup(menuRow("Confirm result", "missing_result:"+t.TournamentID+":"+t.ResultHandID), menuRow("Help", "help:pending")))
}

func (b *Bot) reviewMissingResults(chatID int64, messageID int, key string) {
	pending, err := config.LoadPendingTournaments(filepath.Join(filepath.Dir(b.configPath), "pending_tournaments.json"))
	if err != nil {
		slog.Error("loading missing tournament results", "err", err)
		send(b.tg, chatID, "Could not load missing results. Check the tracker log.")
		return
	}
	for _, entry := range pending {
		t := entry.Tournament
		if entry.Recovery == nil || entry.QuietUntil != nil {
			continue
		}
		if key == "" {
			if entry.Historical {
				b.sendMissingResult(entry)
				return
			}
			continue
		}
		if key == t.TournamentID+":"+t.ResultHandID {
			b.reset()
			b.flow, b.field = "missing_result", key
			b.menuMessageID = messageID
			b.recovery = &entry
			b.recoveryPayoutCents = entry.Recovery.PayoutCents
			b.promptRecoveryAmount(chatID)
			return
		}
	}
	if key != "" {
		b.receipt(chatID, messageID, "This question has expired. Open /pending or /scan last.")
	} else {
		send(b.tg, chatID, "No scan results need confirmation.")
	}
}

func bountyText(e config.PendingTournament) string {
	amount := "unavailable"
	if e.BountyCents != nil {
		amount = "$" + e.BountyCents.String()
	}
	return "\nBounties detected · " + amount + "\nBounties are tracked automatically. Exclude them from your cash prize."
}

func (b *Bot) promptRecoveryAmount(chatID int64) {
	text := "Enter total cash entry cost in USD, including re-entries. Enter 0 for a free entry."
	if b.recoveryPayoutCents == nil {
		text = "Enter your cash prize in USD before deducting the buy-in. Enter 0 for no cash prize."
	}
	b.panel(chatID, b.menuMessageID, "Tournament #"+b.recovery.Tournament.TournamentID+bountyText(*b.recovery)+"\n\n"+text, buttons{menuRow("Cancel", "abort")}, true, func(id int, data string) {
		if b.menuMessageID == id && b.recovery != nil {
			b.handleRecoveryReply(chatID, "cancel")
		} else {
			b.closeMenu(chatID, id)
		}
	})
}

func (b *Bot) handleRecoveryReply(chatID int64, text string) {
	if strings.EqualFold(strings.TrimSpace(text), "cancel") {
		e := *b.recovery
		b.receipt(chatID, b.menuMessageID, "Confirmation cancelled.")
		b.sendMissingResult(e)
		return
	}
	amountCents, err := money.Parse(commaAsDecimal(strings.TrimSpace(text)))
	if err != nil || amountCents < 0 {
		send(b.tg, chatID, "Enter a non-negative USD amount, such as 0 or 2.50.")
		return
	}
	entry := b.recovery
	var costCents money.Cents
	if b.recoveryPayoutCents == nil {
		b.recoveryPayoutCents = &amountCents
		if entry.Recovery.TotalCostCents == nil {
			b.promptRecoveryAmount(chatID)
			return
		}
		costCents = *entry.Recovery.TotalCostCents
	} else {
		costCents = amountCents
	}
	answer := storage.TournamentAnswer{
		Reason:       config.PendingMissingResult,
		TournamentID: entry.Tournament.TournamentID, HandID: entry.Tournament.ResultHandID,
		TotalCostCents: costCents, PayoutCents: b.recoveryPayoutCents,
	}
	id := b.menuMessageID
	b.closeMenu(chatID, id)
	b.queueTournamentAnswer(answer, func(result storage.OperationResult) {
		if result.Err != nil {
			slog.Error("saving result", "err", result.Err)
			b.receipt(chatID, id, "Could not verify this result. Reopen /pending or /scan last.")
			return
		}
		if !result.Found {
			b.receipt(chatID, id, "This result is no longer awaiting confirmation.")
			return
		}
		b.receipt(chatID, id, fmt.Sprintf("✅ Tournament #%s recorded\nCash prize · $%s\nBounties · $%s\nTotal entry cost · $%s\nNet · %s", answer.TournamentID, *answer.PayoutCents, result.BountyCents, costCents, FormatSignedUSD(result.NetCents)))
		b.offerNext(entry.Historical)
	})
}

func (b *Bot) liveQuestions() ([]config.PendingTournament, error) {
	all, err := config.LoadPendingTournaments(filepath.Join(filepath.Dir(b.configPath), "pending_tournaments.json"))
	ready := all[:0]
	for _, e := range all {
		if !e.Historical && e.QuietUntil == nil {
			ready = append(ready, e)
		}
	}
	return ready, err
}

func (b *Bot) offerNext(historical bool) {
	if historical {
		return
	}
	if q, err := b.liveQuestions(); err == nil && len(q) > 0 {
		b.panel(b.chatID, 0, fmt.Sprintf("%d live questions left", len(q)), buttons{pair("Review next", "next", "Done", "done")}, false, func(id int, _ string) { b.closeMenu(b.chatID, id); b.pendingPage(0, 0, true) })
	}
}

func (b *Bot) pendingPage(id, page int, next bool) {
	q, err := b.liveQuestions()
	if err != nil {
		b.sendMessage("Could not load pending tournaments.")
		return
	}
	if len(q) == 0 {
		b.sendMessage("No live tournament questions.")
		return
	}
	start := page * 8
	if start >= len(q) {
		start = 0
	}
	var rows buttons
	for _, e := range q[start:min(start+8, len(q))] {
		label := map[string]string{config.PendingMissingResult: "Result", config.PendingFreerollBuyin: "Entry cost"}[e.Reason]
		if label == "" {
			label = "Ticket or cash"
		}
		rows = append(rows, menuRow(label+" · #"+e.Tournament.TournamentID, e.Tournament.TournamentID))
	}
	if start > 0 {
		rows = append(rows, menuRow("Previous", "prev"))
	}
	if start+8 < len(q) {
		rows = append(rows, menuRow("Next", "next"))
	}
	choose := func(id int, data string) {
		switch data {
		case "prev":
			b.pendingPage(id, page-1, false)
			return
		case "next":
			b.pendingPage(id, page+1, false)
			return
		}
		if id != 0 {
			b.closeMenu(b.chatID, id)
		}
		current, err := b.liveQuestions()
		if err == nil {
			for _, e := range current {
				if e.Tournament.TournamentID == data {
					b.askQuestion(e)
					return
				}
			}
		}
		b.sendMessage("Question unavailable. Refresh /pending.")
	}
	if next {
		choose(0, q[0].Tournament.TournamentID)
		return
	}
	b.panel(b.chatID, id, fmt.Sprintf("Pending live tournaments · %d", len(q)), append(rows, menuRow("Done", "done")), false, choose)
}
