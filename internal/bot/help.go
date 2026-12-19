package bot

import (
	"fmt"
	"strings"
)

const configText = "/menu — open the full menu (settings, notifications, info, money)\n" +
	"/paths — set PokerStars hand history and tournament folder locations\n" +
	"/alerts — configure notification thresholds (downswing, losing streak, Spin & Go daily loss)\n" +
	"/hardstop — configure automatic hard stop rules and lock duration\n" +
	"/schedule — set your poker day start hour for daily loss tracking\n" +
	"/notify — choose which summaries and alerts the bot sends"

var commandList = []struct {
	name string
	desc string
}{
	{"menu", "Open the full menu: settings, notifications, info, money."},
	{"update", "Check versions and queue updates for the poker PC or server."},
	{"deposit", "Log a deposit to your bankroll ledger."},
	{"withdraw", "Log a withdrawal from your bankroll ledger."},
	{"reward", "Record chest or promotional money in your bankroll."},
	{"transactions", "Show deposits, withdrawals and rewards; optional history."},
	{"status", "Show current bankroll and P&L."},
	{"games", "Browse recent games and tournament results."},
	{"pending", "Review unanswered live tournament questions."},
	{"limits", "View loss limits and current progress."},
	{"bankroll", "View balances and the bankroll breakdown."},
	{"version", "Show installed versions."},
	{"stats", "Show filtered performance stats."},
	{"sheet", "Get the Google Sheets URL, or switch to a different sheet."},
	{"storage", "View or switch where your data is stored."},
	{"export", "Export game and balance history as CSV files."},
	{"scan", "Backfill: record everything in your folders not stored yet."},
	{"credentials", "Swap the Google service account credentials file."},
	{"screenname", "Get or change your PokerStars screen name."},
	{"paths", "Configure PokerStars folder locations."},
	{"alerts", "Configure alert thresholds."},
	{"hardstop", "Configure hard stop rules, or trigger one manually."},
	{"schedule", "Set your poker day start hour."},
	{"notify", "Choose which summaries and alerts the bot sends."},
	{"config", "Review settings and open their editors."},
	{"help", "Browse help or read about one command."},
}

const filtersHelp = `Filters may appear in any order. Choose at most one per group.
Type · cash, spins or mtt. Default includes all types.
Period · today (midnight), week (last seven days), month (calendar month), all, or two inclusive YYYY-MM-DD dates.
Outcome · wins, losses or even. Omit for all outcomes.
Stake · stake NL2 for cash or buyin 2.20 for total tournament entry cost in USD.`

var commandHelp = map[string]string{
	"help": `Help

/help — list all commands
/help <command> — show instructions

Example: /help update
Browse categories, choose a command, or use /help update terminal. Buttons expire after five idle minutes.`,
	"update": `Updates

1. Open /update and choose the poker PC, server or both.
2. Wait for the bot to confirm the request was saved.
3. Close PokerStars to let the poker PC update.

Shortcuts
/update pc — update the poker PC
/update server — update the server (split setup)
/update all — update both
/update check — check for a new release

What happens next
• The PC waits for PokerStars to close; offline PCs wait until they reconnect. No further command is needed.
• The server updates independently. Requests keep the selected release.
• The bot reports success or failure after restart.
• Settings, credentials, history, pairing and lock expiry are kept.

Checks run at startup, daily, and when PokerStars opens or closes on the connected poker PC. You get one notice per new version. Updates install only when requested.

If the bot is offline, wait for its saved-request confirmation. Telegram keeps unreceived commands for up to 24 hours.

Older installs or terminal commands:
/help update terminal

Reading /help update does not start an update.`,
	"update terminal": `Update from a terminal

Close PokerStars before updating the poker PC.
On Windows, open PowerShell in the installation folder (default: C:\poker-tracker).

Poker PC:
.\tracker.exe --update

Windows server:
.\tracker-server.exe --update

Standalone collector named tracker-client.exe:
.\tracker-client.exe --update

Accept the administrator prompt if asked.

Linux server (run as the user who installed it):
~/.local/share/poker-tracker/tracker-server --update

After running
• Wait for "Updated ..." or "Already up to date".
• Replace --update with --version to check the installed version.
• In split mode, update both machines separately to matching versions.

The command installs the latest stable release for this machine's role and CPU. Settings, credentials, history, pairing and lock expiry are kept. Running installations restart; stopped ones stay stopped.

Older installs
Versions 4.8/4.9 need a one-time manual installer upgrade in the existing folder. If --update is unrecognized, install the current release there first:
https://github.com/vit-ui/poker-tracker/releases/latest

For Telegram updates: /help update`,
	"stats": `Performance statistics

/stats [type] [period] [outcome] [stake NL2 | buyin USD] [last N] [compare]
` + filtersHelp + `
Examples
/stats spins last 50 compare
/stats cash stake NL5 week
/stats mtt buyin 2.20 month
/stats 2026-11-01 2026-11-30

Last N selects the newest matching games. Compare uses the preceding N matches within the filter or the preceding calendar day, month, seven days or equal date range. Select a period or count to compare.
Averages round fractional cents away from zero. Win rate counts profitable games. ITM counts cash prizes excluding bounties among tournaments with known cash prizes. ROI uses total net divided by total buy-ins. VPIP and PFR are weighted by hands.

Use the buttons to change filters, compare or plot results. The bankroll graph includes all activity in the selected period. The results graph follows the game filters.
Only Save as default changes future /stats requests. Reset defaults restores all games and all time. Explicit arguments replace saved filters for one report.
Related · /games /bankroll`,
	"games": `Game history

/games [N] [type] [period] [outcome] [stake NL2 | buyin USD]
/games id <tournament number>
` + filtersHelp + `
Default · the latest completed game. A period alone returns every match in that period. N is a positive whole number. A cash table session counts once, as does a tournament with re-entries.

Examples
/games 10
/games wins 5 month
/games cash stake NL2
/games mtt 10 buyin 1.10
/games id 123456789

Use numbered buttons to inspect a game, Previous and Next to browse and Back to list to return. Edit result is available for results recovered from hand history, including automatic entries. Enter cash prize and total cost, excluding bounties. Review the balance change before confirming.
Related · /stats /pending`,
	"pending": `Live tournament questions

/pending opens the list of live tournaments awaiting an answer. Select a tournament to confirm a result, entry cost or ticket. Bounties are automatic. Enter cash prize before deducting entry cost and include re-entries in cost. Use Review next to continue. Questions remain after buttons expire.
For historical imports use /scan last. See also /games.`,
	"bankroll": `Bankroll breakdown

/bankroll [YYYY-MM | YYYY-MM-DD]
Shows game profit, deposits, withdrawals and rewards through the end of the selected month or day. Defaults to the current balance.
Examples · /bankroll 2026-11 · /bankroll 2026-11-30
Related · /transactions /status`,
	"version": `Installed versions

/version shows the installed version and the collector's last reported version in split setups. Use /update check to look for a release.`,
	"limits": `Limit progress

/limits shows saved thresholds, remaining daily amounts, the poker-day countdown, rolling results, losing streaks and active locks. Daily loss includes recorded games only. Live table loss is evaluated separately. The enforcement streak includes tournaments. Use the buttons to open /alerts, /hardstop, /schedule or /notify.`,
	"deposit": `Log a deposit

/deposit <amount>
Example: /deposit 50.00

Use the USD amount shown on PokerStars after the deposit clears, not BRL.`,
	"reward": `Record a reward

/reward <amount>
Example: /reward 2.50

Enter chest or promotional money in USD. Rewards increase bankroll without changing game results or loss limits.`,
	"transactions": `Transactions

/transactions [today|week|month|all] — separate totals and net bankroll change
/transactions history [period] — totals and every movement, with Previous/Next pages

Add deposits, withdrawals or rewards to filter by type. History also accepts a positive count. Replace the period with two inclusive dates (YYYY-MM-DD YYYY-MM-DD).
Examples · /transactions history rewards 10 month · /transactions deposits
Use Edit to replace a movement amount and note. Confirm the balance change before saving. Dates and movement types stay fixed.
The default period is all. Today starts at midnight, week means the last seven days, and month starts on the first. History is shown only when requested.
Example: /transactions history month`,
	"withdraw": `Log a withdrawal

/withdraw <amount>
Example: /withdraw 20.00

Use the USD amount shown on PokerStars, not BRL.`,
	"hardstop": `Hard stops

/hardstop — configure rules and duration or choose Lock immediately and a duration
/hardstop now — activate immediately using the saved duration
/hardstop now 10h — lock for 10 hours this time
/hardstop now 1d — lock for one day this time

Overrides accept whole hours, days or weeks (10, 10h, 1d, 1w). They work without a saved duration and do not change automatic settings. An existing longer lock cannot be shortened.

Limits
• Session loss: buy-ins
• Downswing: buy-ins below the rolling 30-day peak
• Losing streak: consecutive losing games
• Daily loss: USD across all games
• Spin & Go daily loss: USD
• Duration: e.g. 12, 48h, 2d or 1w

A hard stop closes PokerStars and blocks the launcher for the full duration. Changing the duration keeps an active lock's original expiry.

Each hard stop limit must be at least its matching alert limit.`,
	"alerts": `Alerts

/alerts — configure warning limits

Limits
• Downswing: buy-ins below the rolling 30-day peak
• Session loss: buy-ins
• Losing streak: consecutive losing games
• Daily loss: USD across all games
• Spin & Go daily loss: USD

Alerts are sent automatically. Each alert limit must be at most its matching hard stop limit.`,
	"menu": `Main menu

/menu — open the full menu

• Setup — folders, schedule, screen name, storage, scan, sheet (Sheets only) and credentials
• Notifications — summaries and alerts
• Hard stop — rules and duration
• Info — status, games, pending questions, limits, version, stats, export and updates
• Money — bankroll breakdown, deposits, withdrawals, rewards and transaction reports
• Help — command list

Tap Back to go up a level or Done to close a root menu.
For update instructions: /help update`,
	"status": `/status

Overview shows current bankroll, game results since midnight, the last seven days, this calendar month and lock status.
Tap Rolling periods for the last 24 hours, 7 days and 30 days together. Tap Overview to return.
Deposits, withdrawals and rewards affect bankroll only. See /bankroll and /limits.`,
	"sheet": `Google Sheet

/sheet — show the current sheet URL
/sheet <name or URL> — switch sheets

Examples
/sheet My Other Bankroll
/sheet https://docs.google.com/spreadsheets/d/...

Sheets storage only. Access is checked before saving; the tracker then restarts automatically.`,
	"storage": `Data storage

/storage — show current storage
/storage reset — clear the active database or sheet after confirmation and backup
/storage local (aliases sqlite, file) — switch to a local file
/storage sheets <name or URL> (aliases sheet, google) — switch to Google Sheets

Before switching
• Close PokerStars.
• The destination must be empty; existing data cannot be merged.
• For Sheets, share the sheet with your service account. If credentials are missing, the bot asks for google_service_account.json.

The bot shows row counts and asks for confirmation before copying. It verifies the full history, then switches storage and restarts.`,
	"export": `Export data

/export — download three CSV files

• Cash sessions
• Tournaments
• Bankroll ledger

Works with local storage and Google Sheets. Empty data sets still include column headers.`,
	"scan": `Import existing history

/scan — scan your PokerStars folders
/scan status — check available progress counts
/scan last — reopen the latest report and review historical missing results
/scan file — scan one .txt export by poker-PC path or Telegram upload (up to 20 MB)

• Safe to repeat: saved sessions are not duplicated.
• No session summaries, alerts or hard stops during import.
• Tournaments needing a ticket/cash or buy-in answer are skipped and counted; play or reopen them live to record them.
• One message reports the totals when the scan finishes.

A large first import to Google Sheets may need a few minutes to sync. Run /scan again after syncing for the full totals.`,
	"credentials": `Google credentials

1. Send /credentials.
2. Attach google_service_account.json, or type skip to cancel.

With Sheets storage, the bot checks access to the current sheet before replacing the key and restarting. Failed validation keeps the old key and sheet; a failed restart helper restores the old key.

With local storage, this supplies credentials for a later switch using /storage sheets <name or URL>.`,
	"screenname": `PokerStars screen name

/screenname — show the last confirmed name and any pending change
/screenname NewHandle99 — change your name (exact capitalisation matters)

Changes are queued until the poker PC validates and confirms them, then collection restarts with the new name.`,
	"paths": `PokerStars folders

/paths — configure hand history and tournament summary locations

• Enter the base folder, without the screen-name subfolder. Example · Documents\PokerStars\HandHistory or C:\Poker\HandHistory.
• Relative paths start at the active Windows desktop user's home. Use a full path if no desktop user is available.
• Changes are queued until the poker PC validates and confirms them.`,
	"config": `/config

Review rules, schedule, storage and notification preferences. Open the settings buttons to make changes. See /limits for progress and /menu for all settings.`,
	"notify": `Notifications

/notify — choose which messages you receive

Summaries
• Cash, tournament, weekly and monthly results: Every, Only wins, Only losses or Off
• Stake changes: On or Off
• Weekly/monthly wins and losses use the whole period's net result.

Alerts
Configure warning limits through /alerts. Preview notifications shows samples without sending a real alert.`,
	"schedule": `Poker day start

/schedule — set the start hour for daily loss alerts and hard stops

Default: 6 (6am local time).
Use a whole hour from 0 to 23. This affects daily limits. Reports such as /status and /stats today begin at midnight.`,
}

func helpText(arg string) string {
	arg = strings.TrimSpace(strings.ToLower(arg))
	if arg == "" {
		var b strings.Builder
		b.WriteString("Available commands:\n")
		for _, c := range commandList {
			fmt.Fprintf(&b, "/%s — %s\n", c.name, c.desc)
		}
		b.WriteString("\nDetails: /help <command>\nExample: /help update\n")
		return strings.TrimRight(b.String(), "\n")
	}
	arg = strings.TrimPrefix(arg, "/")
	if text, ok := commandHelp[arg]; ok {
		switch arg {
		case "version", "limits", "status", "menu", "pending", "paths", "schedule", "notify", "config", "credentials":
			text += "\n\nThis command takes no arguments."
		case "deposit", "withdraw", "reward":
			text += "\n\n/" + arg + " [amount [note]]\nOmit the amount for a prompt. Enter a positive USD amount using a dot or comma. Fractional cents round up. Notes are optional, up to 160 characters. Example · /" + arg + " 10.25 PokerStars\nReview or edit with /transactions history."
		case "export":
			text += "\n\n/export [today|week|month|all] or /export YYYY-MM-DD YYYY-MM-DD. Dates are inclusive. Default is all history. Example · /export month. Running balances remain historical. See /transactions."
		case "hardstop", "alerts":
			if arg == "alerts" {
				text += "\nThis command takes no arguments."
			}
			text += "\n\nSession loss uses the live cash table buy-in. A streak counts consecutive losing games, including tournaments. Drawdown uses results only and the current game's buy-in. Loss and drawdown must exceed the threshold. Turn a threshold off to retain its value. See /limits and /schedule."
		case "sheet":
			text += "\nSwitching sheets does not copy history. Use /storage to migrate."
		}
		return text
	}
	return fmt.Sprintf("No help available for %q.", arg)
}

func (b *Bot) helpPage(chat int64, id int, arg string) {
	groups := []struct{ label, names string }{
		{"Games and reports", "status games pending stats export"},
		{"Money", "bankroll transactions deposit withdraw reward"},
		{"Rules and notifications", "limits alerts hardstop schedule notify"},
		{"Setup and storage", "config screenname paths scan sheet storage credentials"},
		{"Bot and updates", "menu help version update"},
	}
	text := helpText(arg)
	var rows buttons
	if arg == "" {
		for _, g := range groups {
			rows = append(rows, menuRow(g.label, g.label))
		}
	} else {
		for _, g := range groups {
			if arg == g.label {
				text = g.label
				for _, name := range strings.Fields(g.names) {
					rows = append(rows, menuRow("/"+name, name))
				}
			}
		}
		rows = append(rows, menuRow("All commands", "all"))
	}
	b.panel(chat, id, text, append(rows, menuRow("Done", "done")), true, func(id int, d string) {
		if d == "all" {
			d = ""
		}
		b.helpPage(chat, id, d)
	})
}

func (b *Bot) unknown(chat int64, name string) {
	best, score := "", 3
	for _, cmd := range commandList {
		row := make([]int, len(cmd.name)+1)
		for j := range row {
			row[j] = j
		}
		for i, ch := range name {
			prev := row[0]
			row[0] = i + 1
			for j, c := range cmd.name {
				cost := 1
				if c == ch {
					cost = 0
				}
				prev, row[j+1] = row[j+1], min(prev+cost, row[j]+1, row[j+1]+1)
			}
		}
		if n := row[len(cmd.name)]; n < score {
			best, score = cmd.name, n
		}
	}
	text := "Unknown command. See /help."
	if best != "" && name != "" {
		text += " Did you mean /" + best + "?"
	}
	send(b.tg, chat, text)
}
