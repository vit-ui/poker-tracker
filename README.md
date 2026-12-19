# Poker Tracker

Track PokerStars cash games, Spin & Go and tournaments automatically, see your
bankroll in Telegram, and set hard stops that close PokerStars when you reach
your limits. Runs in the background on your Windows poker PC; an optional
Windows or Linux server keeps your bot and history available while that PC is off.

**[Download the latest release](https://github.com/vit-ui/poker-tracker/releases/latest)**
· [What's new](CHANGELOG.md) · [Already installed? Update](#updating)

## Contents

- [Install and start tracking](#install-and-start-tracking)
- [Everyday Telegram commands](#everyday-telegram-commands)
- [Updating](#updating)
- [Alerts and hard stops](#alerts-and-hard-stops)
- [History, storage and exports](#history-storage-and-exports)
- [Running on two machines](#running-on-two-machines)
- [Troubleshooting and backups](#troubleshooting-and-backups)
- [Limitations](#limitations)
- [Development and license](#development-and-license)

## Install and start tracking

1. On your Windows poker PC, enable PokerStars hand-history and tournament-summary
   saving. Note the folders and your exact PokerStars screen name.
2. Download **`PokerTracker-Setup-<version>.exe`** from
   [Releases](https://github.com/vit-ui/poker-tracker/releases/latest) and run it.
   One installer supports Intel/AMD and ARM PCs. Choose the all-local role to
   keep everything on this PC, or [connect to a server](#running-on-two-machines).
3. Choose **Telegram** setup (recommended) or **Manual**. In either case,
   connect your own bot when the setup window opens. Open [BotFather](https://t.me/BotFather),
   send `/newbot`, and paste the token into Tracker. Setup shows the name of
   your bot and the message to send to link your chat. Pick your storage:

   | Storage | What you need |
   | --- | --- |
   | **Local file (SQLite)** | Nothing extra. History lives in `tracker.db` beside the program. |
   | **Google Sheets** | A Google Cloud service account with Sheets and Drive APIs enabled, and an empty sheet shared with it as Editor. |

4. Set the **base** Hand History and Tournament Summary folders, without the
   screen-name subfolder. The tracker adds your screen name itself.
5. In Telegram, use `/status` to check the tracker, `/scan` to import existing
   history, and `/hardstop` to set your limits and lock duration.

Pair the bot in a private chat. Open **Connect Telegram** from Tracker to
replace a token and pair the replacement with your linked account. For an
installation linked to a group, confirm the move to a private chat during setup.
On Linux, run `./tracker-server --connect-telegram` from the installation folder.

Tracker saves the token in its protected credentials folder. Tracking and
automatic protection continue while Telegram is unavailable. Reinstalling in
the same folder preserves Telegram access, settings, and data.

## Everyday Telegram commands

Start with **`/menu`**. Tap an item, **Back** to return, or **Done** to close a
root menu. Use `/help <command>` for details, such as `/help stats` or
**`/help update`**. For terminal update instructions, use `/help update terminal`.
Updates are also in **Menu → Info → Updates**.

| What you want | Command or example |
| --- | --- |
| Bankroll, recent P&L and lock status | `/status` |
| Latest game or recent history | `/games` |
| Overall performance | `/stats` |
| Cash results for the past 7 days | `/stats cash week` |
| Today's Spin & Go results | `/stats spins today` |
| This month's tournament results | `/stats mtt month` |
| Record a deposit, withdrawal or reward in USD | `/deposit 50.00` · `/withdraw 20.00` · `/reward 2.50` |
| View movement totals or paged history | `/transactions month` · `/transactions history all` |
| Check versions or request an update | `/update` |
| Set hard-stop rules and duration | `/hardstop` |
| Lock immediately for the configured duration | `/hardstop now` |
| Warning thresholds | `/alerts` |
| Choose summaries and alerts | `/notify` |
| Download all history as three CSV files | `/export` |
| Import existing PokerStars files | `/scan` |

Temporary menus close with **Done** or when their buttons expire.

Deposits and withdrawals change your bankroll, but never count as poker winnings
or losses. Use the USD amount shown on PokerStars; comma decimals also work.

The Bankroll Ledger now includes a Note column. Existing movements have empty notes until edited.

All buttons expire after five minutes of inactivity. Reports and receipts stay visible. Use /pending for live questions and /scan last for historical results. Check a running import with /scan status. Type start to resume an expired setup choice. Enter cash prizes before subtracting entry costs and exclude all automatic bounties.

Use /bankroll for the current breakdown or /bankroll 2026-11-30 for a closing balance. A month such as 2026-11 also works. Send /deposit, /withdraw or /reward for a prompt, or include a USD amount and optional note of up to 160 characters. /transactions history rewards 10 month shows the latest ten rewards this month. Edit a movement to replace its amount and note after reviewing the balance change. /export week and /export 2026-11-01 2026-11-30 retain original running balances.

/games shows the latest completed game. /games 10 shows the latest ten. Each completed cash table session and each tournament counts once. Use /games id 123456789 to find a tournament. Open a result recovered from hand history and choose **Edit result** to correct the cash prize and total cost. Bounties stay automatic. /status switches between the overview and rolling 24-hour, 7-day and 30-day totals.

Filter /games and /stats by cash, spins or mtt, wins, losses or even, stake NL2 or buyin 2.20, and today, week, month, all or two inclusive YYYY-MM-DD dates. A period without a count shows all matches. Try /stats mtt last 50 compare or /stats month compare. Use the graph buttons for game profit or bankroll. Save as default explicitly remembers the current statistics selection. Reset defaults restores all games and all time.

Use /limits to see the poker-day countdown, remaining daily limits, current tables, drawdown and streaks. The enforcement streak includes tournaments. The cash-only streak is shown separately. /config opens settings, /paths shows collection diagnostics, /notify previews sample messages and /version displays installed versions. Under /hardstop, choosing a duration under Lock immediately activates the lock.

Browse /help by category or use /help games for the syntax, defaults, examples and related commands. Unknown commands can suggest a correction without executing it.

Cash sessions appear after **2 minutes 30 seconds without a table-file update**,
including updates while sitting out. Session-loss warnings and hard stops still
work immediately, per hand. For satellites and zero-buy-in tournaments, answer
the bot's ticket/cash or free/paid question so it can record the entry correctly;
real knockout bounties are retained.

When a summary is missing, Tracker can record a regular Hold’em or Omaha MTT
from a continuous hand history. It multiplies the listed entry price by the
number of entries observed. A numbered elimination without a prize counts as
$0 in cash winnings. Bounties are added separately.

The listed price can differ from the amount paid. Check recovered results in
`/games`, especially if you used a ticket. Tracker asks about uncertain amounts
when it detects gaps, Spins, possible satellites or free entries. Include
re-entries in the cost. A later complete summary takes priority. Run `/scan`
to review existing files and recover previously missed bounties.

## Updating

**Moving from the former `v5.0` release:** Start the update from your existing
Telegram bot using `/update`. After Tracker restarts, use the **Connect Telegram**
button in the Windows update window to link your own bot. If you close the
window or miss it, open Tracker from its installation folder. For a Linux server,
run `~/.local/share/poker-tracker/tracker-server --connect-telegram` locally.
Tracking and automatic protection continue while Telegram setup is pending.

If Telegram stopped responding after a split upgrade, open an interactive SSH
session as the Linux user who installed Tracker and run
`~/.local/share/poker-tracker/tracker-server --connect-telegram`. Use the
installation's actual path if you installed somewhere else. If you also need
to update the server, use its local `--update` command or install the newer
package in the same folder. Removing a release from GitHub leaves the already
installed version in place.

On Windows, closing the progress window leaves the update running. If setup is
pending on a combined installation or Windows server, open its installed
executable again to connect Telegram. On an interactive Linux server install or
local update, Tracker offers setup if the pairing is missing. Unattended installs
leave setup pending and report how to resume it. Existing saved private pairings
carry over. The Windows collector reports its own update status and the server
handles Telegram pairing.

### From Telegram

Send **`/update`**, then choose **Update poker PC**, **Update server** or
**Update both**. An all-local installation offers **Update this PC**. You can
also use `/update pc`, `/update server`, `/update all` or `/update check`.

Wait for the bot to confirm that the request was **saved**. An offline poker PC
receives it when it connects; if PokerStars is open, the tracker waits for you to
close it and continues automatically. The server updates independently. Telegram updates on Windows use the installed
elevated background task; a manually launched unelevated copy reports a
permission failure and can use the terminal alternative. Requests survive restarts, and **both** pins the same release for both machines. Before updating
the bot host, Tracker checks its saved pairing and gives setup instructions if
it cannot continue. The bot
reports progress, confirmed completion or failure; a real failure needs a new
`/update` request.

The bot checks for new stable releases at startup, daily, and when PokerStars
opens or closes on the connected poker PC. It sends one notice per version.
Updates install on request. Menu → Info → Updates shows installed versions,
the latest known stable release, and pending requests.

If the bot's own server is off, Telegram retains unreceived commands for at most
[24 hours](https://core.telegram.org/bots/api#getting-updates). A request becomes
durable locally only after the bot confirms saving it. Install the first release
with this packaged updater manually on both machines. Versions 4.8 and 4.9 used
the retired raw-file format and need this one-time installer upgrade in the
existing folder; settings and history stay in place.

### From a Windows terminal

The terminal command selects the role and CPU automatically and waits for
PokerStars to close on the poker PC. Open **PowerShell**, then enter your
installation folder (the default is `C:\poker-tracker`; use your chosen folder
if different):

```powershell
cd C:\poker-tracker
.\tracker.exe --version
.\tracker.exe --update
```

This works for both all-local and installed collector roles: the Windows
installer names both `tracker.exe`. For a **Windows server**, use:

```powershell
cd C:\poker-tracker
.\tracker-server.exe --version
.\tracker-server.exe --update
```

Accept the administrator prompt if Windows asks. A standalone collector kept
under its download name uses `.\tracker-client.exe --update` instead.

### From a Linux terminal

Open a terminal as the user who installed the server:

```sh
~/.local/share/poker-tracker/tracker-server --version
~/.local/share/poker-tracker/tracker-server --update
```

Wait for **`Updated ...`** or **`Already up to date`**. Run `--version` again to
check the installed version. In split mode, update **both machines** to matching
versions; updating the server does not update the poker PC.

Settings, credentials, history, pairing and active lock expiry stay in place.
A previously running installation restarts; a stopped one stays stopped. The
updater verifies downloads before stopping the running application and requires
the new application to confirm startup before reporting success.

**If `--update` is unrecognized:** install a current release in the existing
folder first. Older releases have no updater. You can also upgrade by rerunning
the latest Windows or Linux installer in the same location.

The Windows installer shows the detected role and installation folder. Leave
**Upgrade existing installation** selected to keep your settings and skip setup
questions. Use **Change configuration or role** only when you intend to change
the installation. An incomplete configuration asks for missing settings. If setup
cannot read the existing configuration or identify its executable, it stops
before installing; do not delete your configuration to bypass that error.

If Windows setup cannot stop the tracker, the error shows whether its shutdown
helper failed to start or returned an error, along with the available details.
It also shows the saved `PokerTracker-shutdown-error.log` path in your Windows
temporary folder. Share that log when reporting the failure.

<details>
<summary>Update recovery and installer details</summary>

If replacement or startup fails, the updater attempts to restore the previous
executable. On Windows, temporary recovery also covers a killed helper or a
restart during replacement: boot/minute recovery restores an unconfirmed update
and the previous task state, or keeps a durably confirmed update. Active locks
retain their original expiry across the brief enforcement interruption.

Do not run setup/uninstall concurrently with a terminal update. Windows may
retain a `.tracker-previous-*` executable until uninstall because the terminal
caller still has the old image open. Terminal updates do not rerun setup or
change the version displayed by the Windows uninstaller.

Releases provide only the Windows installer and Linux server bundle; GitHub also
lists two automatic source archives. Updates download the matching installer,
verify its size and GitHub SHA-256 digest, and extract only the executable needed
by this machine. They do not rerun the setup wizard or register services.
Development builds cannot update an installation.

</details>

## Alerts and hard stops

Use **`/alerts`** for warnings and **`/hardstop`** for rules that close PokerStars.
Set a duration before enabling a hard-stop rule or using `/hardstop now` without an override.
Use `/hardstop now 10h` or `/hardstop now 1d` for a one-time duration, even without a saved duration. Whole hours, days and weeks are supported; saved automatic settings stay unchanged and an existing longer lock cannot be shortened.

| Rule | Measures |
| --- | --- |
| Session loss | Loss in cash buy-ins, checked per hand |
| Downswing | Drawdown in buy-ins from the rolling 30-day results peak |
| Consecutive losses | Losing cash sessions |
| Daily loss | USD losses across all games in your poker day |
| Spin & Go daily loss | USD losses in Spin & Go in your poker day |

Durations accept whole hours, days or weeks: **`12`**, **`48h`**, **`2d`**, **`1w`**.
A hard stop runs its **full duration and cannot be cancelled**. Changing the
configured duration does not change an existing lock's expiry. PokerStars is
closed again if reopened while locked.

An enabled hard-stop threshold must be at least its matching enabled alert
threshold. Turn a rule off without losing its saved number; disabling a hard-stop
rule asks for confirmation. `/schedule` sets the poker-day start hour (default
**06:00**). `/notify` filters cash, tournament, weekly and monthly summaries to
**Every**, **Only wins**, **Only losses**, or **Off**, and toggles stake-change notices.

**While the poker PC is offline:** rules and schedules still save on the server.
`/hardstop now` saves a request whose duration starts immediately. The PC
applies only the remaining time when it reconnects; expired requests do not start
a new lock. `/status` shows expiry, time remaining, offline state and pending PC
confirmation. Dates follow the poker PC's last reported timezone across server
restarts, refreshed when that PC reports again.

The collector enforces an active lock even while disconnected from its server.
Successful PokerStars closures produce Telegram notices; offline notices arrive
after reconnection and keep the original closure time.

## History, storage and exports

| Task | Command |
| --- | --- |
| Scan files already in your PokerStars folders | `/scan` |
| Scan one PokerStars history or tournament summary file | `/scan file` |
| Export cash sessions, tournaments and ledger | `/export` |
| Show the current storage backend | `/storage` |
| Clear history in the current database or Sheet | `/storage reset` |
| Move history to SQLite | `/storage local` |
| Move history to an empty, shared Google Sheet | `/storage sheets My Tracker` |
| Open the current sheet | `/sheet` |
| Switch to a different sheet | `/sheet My Other Tracker` or `/sheet <URL>` |
| Replace the Google service-account key | `/credentials`, then attach the JSON file |
| Show or queue a new screen name | `/screenname` or `/screenname NewHandle99` |
| Edit PokerStars base folders | `/paths` |
| List configuration commands | `/config` |

**Scan:** `/scan` scans the configured folders. `/scan file` accepts a single
PokerStars `.txt` export, either as a path on the connected poker PC or as a
Telegram attachment up to 20 MB. An export can contain multiple cash sessions
and tournaments, and may include official tournament summaries. Scans produce
one result report without hard stops or session summaries. The report
counts new and already-recorded cash hands. Live file corrections update the
original contributions and ledger totals. Older aggregate sessions keep their
recorded totals, and a matching live file can add their hand IDs.

Tournament imports use the largest available playing sample and reconcile
knockout bounties separately. Tournament summaries that need a ticket/cash or
free/paid answer are skipped and counted. Sheets scans follow API quota pacing.

**Storage reset:** Close PokerStars and keep the poker PC connected. Run
`/storage reset` and confirm to empty cash sessions, tournaments, and the
bankroll ledger in the active backend. The tracker saves a recovery snapshot
in `storage-backups/` on the storage machine first. The database path or Sheet
ID, settings, and active locks are preserved. Use `/scan` to reimport old files
when you want them back in history.

**Storage migration:** close PokerStars and keep the poker PC connected. The
destination must be empty; histories are not merged. Confirm the row counts in
Telegram. The tracker verifies the copy before switching and restarting. If
needed, `/storage sheets ...` asks you to upload the service-account key first.
Exports have the same three-file format on both backends, including headers for
empty datasets.

**Missing tournament results**

The tracker waits 150 seconds after a completed
hand shows your finish. If PokerStars has supplied enough information, it records
the result automatically. Otherwise it asks for the missing cash payout or total
cash entry cost. The price shown in a hand header is for one entry. Include any
re-entries in the amount you confirm and enter zero if you paid no cash.

Older histories are evaluated during folder and file scans. Use **Review missing
results** in the scan report to confirm them. If the official summary arrives
later, it updates the same
tournament and bankroll entry, including any newly known field size.

**Folder edits:** use the base folder without your screen name. Relative Windows
paths resolve against the active desktop user's home; otherwise provide a full
drive or UNC path. Drive-relative paths such as `C:AppData` are rejected.
`/paths` and `/screenname` changes stay pending until the poker PC validates,
saves and activates them. Invalid edits keep the previous settings; send a
corrected value to replace a pending edit.

**Accounting:** money uses whole USD cents; fractional cents round up in
magnitude (`$1.001` → `$1.01`). Session corrections update the existing result
and subsequent ledger totals. Deposits and withdrawals stay separate from
results, drawdown and streak calculations. Bounties are included once.

<details>
<summary>Sheets connectivity and configuration changes</summary>

If Sheets is unreachable, writes queue locally. The bot sends one notice, a
reminder every 30 minutes while offline, and confirmation after syncing.
New money movements carry operation IDs to avoid duplicate recovery writes.
Older entries without IDs retain at-least-once recovery and may duplicate an
append if its acknowledgement was lost; equal amounts are never merged.

Queued writes must finish before migration or switching sheets. The tracker
drains accepted work and records pending cash before switching. Migration copies
raw history, IDs, totals and partial tournaments, and verifies counts, ledger
amounts and bankroll. Sheets stores timestamps with minute precision.

`/sheet <name or URL>` validates access and restarts automatically. `/credentials`
validates a replacement against the active sheet before replacing the key; type
`skip` to cancel. A restart-helper failure restores the previous setting or key.
On SQLite, credentials can be saved for a later migration without restarting.

</details>

## Running on two machines

Use this if you want Telegram commands and history available while your poker
PC is off. Keep collector and server on **matching versions**.

| Machine | Role |
| --- | --- |
| Windows poker PC | Collector: watches PokerStars files and enforces locks |
| Always-on Windows or Linux machine | Server: stores history, runs Telegram and evaluates rules |

1. Install the server:

   - **Windows:** run `PokerTracker-Setup-<version>.exe` and choose **Run a server
     on this PC**. Configure through Telegram or in the installer.
   - **Linux (amd64 or arm64):** download `PokerTracker-Server-linux.tar.gz`,
     extract it, and run `PokerTracker-Server-linux`. It installs in
     `~/.local/share/poker-tracker` as your user. It asks for elevated approval
     only to enable startup without login; you may skip that step.

2. Connect your Telegram bot on the server using the same BotFather steps as
   a one-PC install. Copy the connection string shown by server setup:
   `tracker://192.168.1.40:8443/<token>#fp=<fingerprint>`.
3. On the poker PC, run the Windows installer, choose **Connect to a server**,
   and paste the string. You can also run `tracker-client --setup` for a fresh
   standalone collector.

The poker PC initiates an encrypted, authenticated TLS connection to the server.
Only the PC needs to reach that server address; your phone communicates through
Telegram. On Linux, print the connection string again with:

```sh
~/.local/share/poker-tracker/tracker-server --pair
```

Fresh server setup can start with SQLite before Google credentials are available.
To move to Sheets afterward, pair the PC, close PokerStars, and use
`/storage sheets <name or URL>` in Telegram.

<details>
<summary>Linux setup dialogs</summary>

Desktop setup uses zenity on GTK desktops or kdialog on KDE. If neither is
available, or on a headless machine, run the installer from a terminal to answer
its prompts. The user service runs while logged in unless startup without login
was enabled. Rerunning the installer preserves the existing storage choice.

</details>

<details>
<summary>Move an existing all-local installation to a server</summary>

Configure the destination server's storage first. Close PokerStars and rerun the
Windows installer **in the existing tracker folder**, choose **Connect to a
server**, and paste its connection string. Accept the offered history transfer.
Running `tracker-client --setup` alone does not transfer an all-local installation.

The destination needs empty history, no connected collector, and no pending cash,
tournament questions, collector edits or unconfirmed hard-stop deliveries. Saved
Telegram chats must match; an unset destination chat is copied from the source.
Pending Sheets writes must finish. Histories are never merged.

History, running totals, rules, notifications, schedules and unanswered tournament
questions move together. Each machine keeps its own Google credentials, storage
configuration and pairing identity. Source history and the original executable
are retained. Active protection keeps its original expiry. If protection has not
been confirmed by the collector, keep the tracker running until it is confirmed
and retry. The destination takes over Telegram only after verified handover.

If interrupted, rerun setup in the same folder with the **same connection
string**. A disconnection never counts as success. Verified rollback removes
only transfer-owned rows and restores the source; it refuses to erase newly
accepted destination work. If the destination cannot be reached, keep the saved
files and retry later. Older executables unable to identify their role need an
upgrade in their existing role first; older protocols/schemas are unsupported.

</details>

## Troubleshooting and backups

| Symptom | What to check |
| --- | --- |
| No cash session yet | Wait 2 min 30 sec after the last table-file update. Check `/paths` and `/screenname`. |
| No historical results after setup | Run `/scan`; review its skipped-tournament count. |
| Folder/name edit stays pending | Keep the poker PC online. Check the bot's validation message and send a corrected value if needed. |
| Saved folders unavailable at startup | Collection stays inactive. Correct `/paths`; commands and hard-stop enforcement remain available. |
| Bot unavailable with an all-local setup | The poker PC must be on and connected. Use a separate server for access while it is off. |
| Sheets unavailable | Let queued results sync; the bot reports recovery. |
| `--update` unknown | Install the latest release in the existing folder first. |
| GitHub release check returns 404 | The default updater requires publicly accessible releases; the repository owner must make the releases public before downloads work. |
| Another failure | Check `tracker.log` beside the executable on the affected machine. |

A pending update prevents storage migration and deployment transfer until the
update finishes. Do not run setup/uninstall while a background update is active.

Back up the **installation folder**, including settings, local database,
credentials, pairing and saved protection/recovery state. Keep the original
PokerStars histories too: they recover file bytes the tracker had not received.
A normal Windows uninstall removes both credentials, local player data, and
storage reset backups. Silent uninstall preserves them for upgrades. Prefer the updater or rerun the
installer to upgrade.

<details>
<summary>Recovery files and background operation</summary>

Preserve `pending_cash.json`, `lockfile.json`, `hardstop_deliveries.json`,
`collector_observation.json`, `collector_clock.json`, `collector_closures.json`
and `closure_notifications.json` with their respective installation.
Also preserve `requested_update.json`, `collector_updates.json` and
`update_notices.json` for saved updates, collector results and notice receipts. In split
mode, closure receipts live on their respective PC/server; in all-local mode,
they are together. Keep pending tournament questions and any saved transfer or
update-recovery state as well.

Pending cash retains each table's remaining quiet interval across restart and
requests its source file again. An unchanged recovery upload preserves its
deadline; later corrections update the existing session. Saved collector clocks
preserve offline date windows and prefer the latest saved observation.

Windows Task Scheduler restarts failures and checks every minute for a stopped
process. The collector reconnects every 30 seconds, checks active locks every
second and retains 30-second idle checks. Setup suspends scheduled recovery
while replacing/configuring an installation and restores it on completion or
cancellation. Controlled stops drain accepted work and save pending cash.

Logs are capped at 5 MB with one `tracker.log.old`. If a log cannot open, logging
is discarded. Technical errors are logged; user-facing notices go through the
bot. Closure notifications are at least once: a crash after Telegram accepts a
message but before its receipt is saved may produce a duplicate.

</details>

## Limitations

- Single-user PokerStars tool; all-local Telegram access requires the PC to be on.
- VPIP/PFR use Hold'em and Omaha preflop actions. Stud/draw hands contribute to
  hand counts, so mixed-game percentages are diluted and all-stud/draw shows zero.
- Satellite detection needs structural clues in the summary; tournaments without
  those clues may not be identified. `/scan` reports official summaries skipped for entry-cost confirmation and links to missing-result questions.
- A hard-stop lock has no cancel or bypass command.

## Development and license

Builds, tests, architecture and contribution rules are in
[contributor guide](.github/CONTRIBUTING.md). Recent additions and fixes are in the
[Changelog](CHANGELOG.md).

© 2026 Vitor Cipriano. Released under the [PolyForm Strict License 1.0.0](LICENSE).
See the license for permissions and restrictions. Provided as-is, without
warranty; not affiliated with or endorsed by PokerStars.

### Rewards and transactions

Use `/reward <USD amount>` for chest or promotional money. Like deposits and withdrawals, rewards affect bankroll but not game P&L, drawdown, streaks or loss limits.

`/transactions [today|week|month|all]` shows separate movement totals and their net bankroll change, defaulting to all time. Add `history` before the period to browse every matching movement, newest first, using Previous/Next buttons, or open **Transactions** from the Money menu. Today starts at midnight, week covers the last seven days, and month starts on the first, matching `/stats`.

Windows updates synchronize the version shown in Settings → Apps after the new executable confirms startup. Portable installations do not create an installed-app entry. A metadata error means the executable updated but Windows could not refresh its display fields; the error does not roll back a confirmed update.

Rebuilt releases with the same version are skipped by `/update`. Install the rebuilt package manually if that version is already installed. Telegram command suggestions are managed separately through BotFather’s `/setcommands`; updating the executable does not replace that list.

Windows setup, uninstall and update helpers use administrator access to verify and gracefully stop tracker processes running as SYSTEM. They temporarily enable the administrator token’s existing debug privilege and restore its previous state afterward; installation-path checks remain in effect. Accept the Windows administrator prompt when upgrading.
