package bot

import (
	"fmt"
	"strings"
	"time"

	"github.com/vit-ui/self-tracker/internal/config"
	"github.com/vit-ui/self-tracker/internal/hardstop"
	"github.com/vit-ui/self-tracker/internal/money"
	"github.com/vit-ui/self-tracker/internal/storage"
)

func (b *Bot) version(chat int64) {
	if b.updater == nil {
		send(b.tg, chat, "Version information unavailable.")
		return
	}
	local, err := b.updater.Report()
	if err != nil {
		send(b.tg, chat, "Cannot read installed version.")
		return
	}
	if b.updater.Role == "combined" {
		send(b.tg, chat, "Poker Tracker · "+local.Version+" (combined)")
		return
	}
	b.queueUpdates(nil, func(r storage.OperationResult) {
		pc := r.Updates.Report.Version
		if pc == "" || r.Err != nil {
			pc = "unavailable"
		} else if !r.CollectorOnline {
			pc += " (last reported)"
		}
		send(b.tg, chat, "Server · "+local.Version+"\nPoker PC · "+pc)
	})
}

func (b *Bot) diagnostics(chat int64) {
	b.queueOperation(nil, func(r storage.OperationResult) {
		if r.Err != nil {
			send(b.tg, chat, "PC settings unavailable.")
			return
		}
		s := r.CollectorSettings
		text := "PC offline. Changes wait for reconnection."
		if r.CollectorOnline {
			text = "PC online."
		}
		if s.Pending != nil {
			text += "\nSettings awaiting PC confirmation."
		}
		if s.Watching {
			text += "\nLast report · collection active."
		} else {
			text += "\nCollection inactive or unconfirmed. Check /screenname and both /paths folders on the PC."
		}
		if s.CollectionError != "" {
			text += "\n" + s.CollectionError
		}
		if s.Error != "" {
			text += "\n" + s.Error
		}
		send(b.tg, chat, text)
	})
	b.pendingOperations[len(b.pendingOperations)-1].request.CollectorSettings = true
}

func (b *Bot) lockMenu(chat int64) {
	b.panel(chat, 0, "Tap a duration to lock PokerStars immediately. An active lock cannot be shortened.", buttons{menuRow("Saved duration", "saved"), pair("1 hour", "1h", "6 hours", "6h", "12 hours", "12h"), pair("1 day", "1d", "1 week", "1w"), menuRow("Back", "done")}, false, func(id int, d string) {
		b.closeMenu(chat, id)
		if d == "saved" {
			d = ""
		}
		b.handleHardstopCommand(chat, "now "+d)
	})
}

func (b *Bot) preview(chat int64) {
	examples := []string{"Cash · NL2 · 100 hands · +$1.20", "Tournament · 4th of 80 · +$9.00", "Weekly · 12 games · +$3.50", "Monthly · 52 games · −$2.25", "Stake changed · NL2 → NL5", "Daily loss alert · $10.50 lost"}
	send(b.tg, chat, "Notification examples (sample amounts)\n\n"+strings.Join(examples, "\n\n"))
}

func room(label string, netCents money.Cents, threshold *money.Cents) string {
	if threshold == nil {
		return ""
	}
	remainingCents, err := money.Add(*threshold, netCents)
	if err != nil {
		return "\n" + label + " · unavailable"
	}
	if remainingCents < 0 {
		return "\n" + label + " · exceeded"
	}
	return "\n" + label + " · $" + remainingCents.String() + " to threshold"
}

func (b *Bot) limits(chat int64, settings bool) {
	cfg, err := config.LoadConfig(b.configPath)
	if err != nil {
		send(b.tg, chat, "Could not load limits.")
		return
	}
	now := storage.AsStoredClock(b.now())
	start := hardstop.PokerDayStart(cfg, now)
	text := "Alerts"
	for _, k := range alertKeys {
		text += "\n" + alertLabel(k) + " · " + thresholdDisplay(cfg, "alerts", k)
	}
	text += "\n\nHard stops"
	for _, k := range hardstopKeys {
		text += "\n" + hardstopLabel(k) + " · " + thresholdDisplay(cfg, "hardstop", k)
	}
	text += fmt.Sprintf("\n\nPoker day starts at %s · next in %s", start.Format("15:04"), start.AddDate(0, 0, 1).Sub(now).Round(time.Minute))
	rows := buttons{pair("Alerts", "menu:alerts", "Hard stops", "menu:hardstop"), pair("Schedule", "menu:schedule", "Notifications", "menu:notify"), menuRow("Done", "menu:cancel")}
	if settings {
		text += "\n\nStorage · " + b.currentBackend() + "\nNotifications"
		for _, k := range summaryKeys {
			text += "\n" + summaryLabel(k) + " · " + summaryModeLabel(config.SummaryMode(summaryModePtr(cfg, k)))
		}
		stake := "On"
		if !config.FlagEnabled(cfg.Notifications.StakeChange) {
			stake = "Off"
		}
		text += "\nStake changes · " + stake + "\n\n" + configText
		rows = append(buttons{pair("Setup", "menu:root:setup", "Limits", "limits")}, rows...)
		b.panel(chat, 0, text, rows, false, nil)
		return
	}
	b.progress(func(r storage.OperationResult) {
		ledger, e := b.store.GetLedgerEntriesSince(time.Time{})
		tours, err := b.store.GetTournamentsSince(start)
		if r.Err != nil || e != nil || err != nil {
			send(b.tg, chat, text+"\nProgress unavailable. Check /storage."+b.lockStatus())
			return
		}
		var cash []storage.LedgerEntry
		for _, entry := range ledger {
			if entry.Type == "cash_session" {
				cash = append(cash, entry)
			}
		}
		peakCents, currentCents := hardstop.DownswingEquityCurve(ledger, now)
		text += fmt.Sprintf("\n\n30-day results · peak %s · current %s\nDrawdown $%s\nLosing streak · %d games · %d cash games only", FormatSignedUSD(peakCents), FormatSignedUSD(currentCents), peakCents-currentCents, hardstop.CurrentStreak(ledger), hardstop.CurrentStreak(cash))
		var dayCents, spinCents money.Cents
		for _, entry := range hardstop.PokerDaySessionEntries(ledger, cfg, now) {
			dayCents += entry.AmountCents
		}
		for _, t := range hardstop.SpingoOnly(tours) {
			spinCents += t.NetCents
		}
		a, h := config.EffectiveAlerts(cfg.Alerts), config.EffectiveHardstop(cfg.Hardstop)
		text += "\n\nPoker day · " + FormatSignedUSD(dayCents) + room("Alert", dayCents, a.DailyLossCents) + room("Hard stop", dayCents, h.DailyLossCents)
		text += "\nSpin & Go · " + FormatSignedUSD(spinCents) + room("Alert", spinCents, a.SpingoDailyLossCents) + room("Hard stop", spinCents, h.SpingoDailyLossCents)
		text += "\nActive cash tables"
		if len(r.ActiveCash) == 0 {
			text += " · none reported"
		}
		for _, c := range r.ActiveCash {
			text += "\n" + c.Stake + " · " + FormatSignedUSD(c.NetCents)
			if c.BuyInCents > 0 {
				ratio := money.Ratio(c.NetCents, c.BuyInCents)
				text += fmt.Sprintf(" · %.2f buy-ins", ratio)
				if a.SessionLossBuyins != nil {
					text += fmt.Sprintf(" · %.2f to alert", max(0, *a.SessionLossBuyins+ratio))
				}
				if h.SessionLossBuyins != nil {
					text += fmt.Sprintf(" · %.2f to stop", max(0, *h.SessionLossBuyins+ratio))
				}
			} else {
				text += " · buy-in unavailable"
			}
		}
		text += "\nBuy-in thresholds depend on the game being evaluated." + b.lockStatus()
		b.panel(chat, 0, text, rows, true, nil)
	})
}
