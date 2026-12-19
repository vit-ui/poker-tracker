# Changelog

Release Please tracks new releases with `vMAJOR.MINOR.PATCH` tags. The legacy
entries below use the version labels in effect when those changes shipped.

## Unreleased

- Automatically recover regular MTT results from continuous hand histories, include observed re-entries, correct earlier busts and allow edits through /games.

- Recover explicit tournament payouts, including first-place and knockout prizes, and count bounties reported as `wins the $… bounty for eliminating`.

- Expand /help with categories, complete argument guidance and contextual help buttons.

- Add /limits, /version, configuration and collection details, manual lock buttons and notification previews.

- Replace /lastsession with /games, add rolling status periods, expand /stats and support confirmed tournament corrections.

- Add /bankroll, interactive money entry, transaction filters, confirmed corrections and period exports.

- Expire buttons after five idle minutes, show bounty-aware receipts and add /pending, /scan status and /scan last.

- Store optional movement notes in the ledger and preserve them during migration.

- Name Windows setup choices and share role detection between upgrades and scripted setup.

- Group the Google Sheets steps in Telegram setup and share progress saving across prompts.

- Use one poker-result classification for summaries and hard stops, and share the downswing window with trigger deduplication.

- Name canonical and historical Sheets cash-session IDs in both storage backends.

- Make the cash parser’s full-reparse decision explicit when a saved offset becomes invalid.

- Share the Sheets partial tournament row layout between live collection and storage migration.

- Reuse the durable file replacement code for Windows updates and configuration,
  and save update recovery journals through the shared update-state writer.

- Share role reporting and installation directory lookup across all three commands.
  Both collector commands now use the same lock check.

- Adopt self-documenting code and remove explanatory comments across the project.

- Show current versions in the Telegram update menu without repeating old
  completion receipts after a terminal update.
- Check the saved Telegram pairing before a bot-host update and show a local
  setup prompt or recovery command when pairing is pending. Report Windows
  collector updates separately from server and Telegram status.
- Check for stable releases when PokerStars opens or closes.
- Recover missing tournament results from completed hand histories. Scan reports
  link to confirmations for missing payouts or total entry costs. Official
  summaries can correct a recovered result and its existing ledger entry.
- Save tournament results and bankroll corrections together in Google Sheets.
- Keep configured tracking, storage and automatic hard stops running while
  Telegram is unconfigured or unreachable. Use Connect Telegram to replace a
  token live and pair only with a private chat.
- Resolve and validate Google Sheets storage during setup. Show progress from
  the start of Windows updates and allow the window to close during the update.
- Count each cash hand once across overlapping imports and live collection.
  Show new and already-recorded hands in scan reports, and retain ownership in
  storage transfers and recovery.
- Preserve tournament stats from the largest import sample and reconcile
  knockout bounties independently.
- Support custom Linux service paths with spaces and systemd special characters.
  Preserve the Google service-account key during silent Windows uninstall.

## [6.0.1](https://github.com/vit-ui/poker-tracker/compare/v6.0.0...v6.0.1) (2026-12-19)


### Bug Fixes

* recover regular MTT results from continuous hand histories ([fa5cdc0](https://github.com/vit-ui/poker-tracker/commit/fa5cdc0533f0f382e2b803d70f4e6b679b862e61))
* recover tournament prizes and missed knockout bounties ([dc1a87b](https://github.com/vit-ui/poker-tracker/commit/dc1a87b81c51c0179b6f6a954d1beeee4f40c954))

## [6.0.0](https://github.com/vit-ui/poker-tracker/compare/v5.1.2...v6.0.0) (2026-12-14)


### ⚠ BREAKING CHANGES

* replace lastsession with game history and performance reports

### Features

* browse and correct transactions and export date ranges ([09ba21f](https://github.com/vit-ui/poker-tracker/commit/09ba21f8c3df6666f2ec4bc17f9e6eb5cf0a1acc))
* expand command help and contextual Telegram navigation ([de9a375](https://github.com/vit-ui/poker-tracker/commit/de9a375d81c12ed6805fdd88b6f6386ebcc309ec))
* replace lastsession with game history and performance reports ([f9aa55f](https://github.com/vit-ui/poker-tracker/commit/f9aa55fa4c8265daa596ecc43631cd8b132c93ee))
* report limits and collector state in Telegram ([e3d5ac6](https://github.com/vit-ui/poker-tracker/commit/e3d5ac6bfa5b5c871b31a1b8d08dec4776914222))
* support ledger notes and checked movement corrections ([bc147c1](https://github.com/vit-ui/poker-tracker/commit/bc147c1e379348430dd040e19d7c93099cf52213))


### Bug Fixes

* expire Telegram buttons and reconcile tournament receipts ([ee67522](https://github.com/vit-ui/poker-tracker/commit/ee67522fbb17db8d5b66d7668943654a4b2b7011))

## [5.1.2](https://github.com/vit-ui/poker-tracker/compare/v5.1.1...v5.1.2) (2026-11-27)


### Bug Fixes

* hide superseded update receipts from Telegram ([db58b86](https://github.com/vit-ui/poker-tracker/commit/db58b865c51c85ff87cc9fd3aa57da821159ae88))

## [5.1.1](https://github.com/vit-ui/poker-tracker/compare/v5.1.0...v5.1.1) (2026-11-24)


### Bug Fixes

* surface pending Telegram setup during upgrades ([f5966bb](https://github.com/vit-ui/poker-tracker/commit/f5966bbd5bb8285065db91a1387f0c6695f65066))

## [5.1.0](https://github.com/vit-ui/poker-tracker/compare/v5.0.1...v5.1.0) (2026-11-23)


### Features

* recover missing tournament results from hand history ([810931e](https://github.com/vit-ui/poker-tracker/commit/810931e11d21923d3fa7bb0890b81447537d7f17))


### Bug Fixes

* address the v5.0.1 reliability audit ([b5e8af4](https://github.com/vit-ui/poker-tracker/commit/b5e8af44084440530ea843ef4f174a3cc7088735))
* check for updates when PokerStars opens or closes ([bc4fc1b](https://github.com/vit-ui/poker-tracker/commit/bc4fc1b9087a935ed94461e6dbdbfec71aad8543))

## [5.0.1](https://github.com/vit-ui/poker-tracker/compare/v4.0.0...v5.0.1) (2026-11-20)

### Update from the former v5.0 release

Start with `/update` in your existing Telegram chat. Once Tracker starts, click **Connect Telegram** in the Windows update window to link your own bot. On a headless Linux server, run `~/.local/share/poker-tracker/tracker-server --connect-telegram`. Tracker keeps its settings and history and continues automatic protection while Telegram setup is pending.

### Changes

- Keep the destination intact when a storage migration is refused or interrupted.
- Evaluate loss streaks and drawdowns by play date so historical imports
  leave recent losses visible to protection.
- Evaluate live cash losses only after the hand reaches its summary.
- Connect your own Telegram bot through one setup step shared by new
  installations and updates. Store the credential on the machine running the
  bot and keep automatic protection active while Telegram setup is pending.
- Show a Windows progress window with the actual update stage.
- Let live hand and lock processing continue between file-scan writes.
- Keep complete single-table scans aligned with live session identity and
  preserve previously recorded tournament bounties on partial imports.
- Remove saved storage reset snapshots on normal Windows uninstall and
  preserve them during silent uninstall.

## [4.0.0](https://github.com/vit-ui/poker-tracker/compare/v3.0.0...v4.0.0) (2026-11-20)

- Rebuild the release history around the installation and updater compatibility
  changes. Release Please opens a release PR and publishes the verified
  installers after the maintainer merges it.
- Group Windows and Linux packaging by platform and check pull requests with
  shared CI and Conventional Commit tooling.
- The final reconstructed era includes safe shutdown and recovery, installer
  upgrades that preserve the existing role and data, and the package-based
  updater. Old `v4.8` and `v4.9` builds used raw download assets and require
  an installer upgrade to adopt that format.
- This era also includes Telegram update controls, separate reward and money
  reports, one-time hard-stop durations, mixed-file scans, and storage reset
  with a recovery snapshot. Use `/hardstop now` in place of `/hardstop trigger`.
- Historical installers through this release contain no Telegram credential.
  Users on the former `v5.0` should keep that installation until `v5.0.1`
  is available through `/update`.

## Reconstructed historical releases

| Release | Source commit | Installers |
| --- | --- | --- |
| `v1.0.0` | [62c4262](https://github.com/vit-ui/poker-tracker/commit/62c426228b9f8177219cb9fea726982c8ebfb7b4) | Windows |
| `v2.0.0` | [e76db5c](https://github.com/vit-ui/poker-tracker/commit/e76db5cfe3bf8b8c44e027759b6bff57a0dc1108) | Windows and Linux |
| `v3.0.0` | [97789b3](https://github.com/vit-ui/poker-tracker/commit/97789b37f6124e7bfd46130a03c87c2c0ed6c74c) | Windows and Linux |

### 3.0.0

Store money and saved loss thresholds in integer cents. Older dollar-based
SQLite and settings data require migration or reconfiguration. This era adds
split deployment handover, collector reconnection, and safer service shutdown.
File scans import history, and export drops the unused Time Analysis CSV.

### 2.0.0

Move Linux installations from the system-wide root service to a per-user
systemd service. Set up an existing Linux server under the intended user.
Includes optional SQLite storage, CSV export, Telegram menus, and separate
collector and server roles. One Windows installer supports both architectures.
The rebuilt Windows installer applies the Inno syntax correction from old
`v4.1` in its build copy.

### 1.0.0

First stable Windows release. Tracks cash and tournaments through Google
Sheets and sends results and loss-limit alerts through Telegram.

## Legacy release notes

## v5.0 — 2026-11-19

- Extend `/scan` to handle mixed hand-history exports from a poker-PC file path or a Telegram attachment.
- Add `/storage reset` to clear history in the active backend after backing it up.
- Keep Updates and transaction history in the Telegram menu with Back and Done navigation.
- Delete Telegram menus after five idle minutes and reject taps on expired buttons.

## v4.13 — 2026-11-18

### Fixed

- Let elevated Windows setup, uninstall and update helpers verify SYSTEM-owned tracker processes by temporarily enabling the administrator token’s existing debug privilege, then restoring it. Preserve installation-path checks and graceful cleanup.

## v4.12 — 2026-11-18

### Added

- Record chest and promotional money with `/reward`, separately from deposits and game results.
- Show movement totals with `/transactions` and browse complete period history with `/transactions history` and Previous/Next buttons.

### Fixed

- Synchronize Windows installed-app version and display name after confirmed updates, including recovery, without rerunning setup.

- Show the Windows launch error or captured tracker shutdown error when setup
  cannot stop an installation, and save failure details to a persistent temporary
  log instead of displaying only a generic instruction to close the tracker.

### Changed

- Replace `/hardstop trigger` with `/hardstop now`; accept one-time durations such as `10h` or `1d` without changing automatic settings or shortening active locks.

- Shorten Telegram command help with clear steps, sections and examples. Keep
  `/help update` focused on Telegram updates and move terminal commands and
  older-install guidance to `/help update terminal`.
- Correct screen-name and folder help to describe queued PC confirmation, and
  clarify that switching Google Sheets restarts the tracker automatically.

## v4.11 — 2026-11-13

### Fixed

- Run release checks and builds concurrently while requiring both checks and
  installer packaging to pass before publication, removing the added serial wait.
- Detect the existing Windows collector, combined or server role and default to
  upgrading it without repeating first-time setup or rewriting configuration.
  Configuration and role changes remain an explicit choice. Stop before making
  changes when the existing configuration or executable role cannot be read.

- Keep periodic Sheets recovery, cash finalization and hard-stop retries running
  alongside update-status checks.
- Preserve completed or failed PC update results when delayed acceptance replies
  or progress reports arrive, preventing false pending status and blocked settings.

## v4.10 — 2026-11-13

### Fixed

- Restore the release to two uploaded installers (four visible entries including
  GitHub's source archives). Stop publishing individual executables and
  `SHA256SUMS`. Internal CI builds still cover every role and architecture.
- Terminal and Telegram updates download those same installers, validate their
  GitHub SHA-256 digest and size, and extract only the required executable before
  the existing startup-confirmed replacement. Extraction does not install or
  change settings/services. Versions 4.8/4.9 need one manual installer upgrade
  to adopt this format.

## v4.9 — 2026-11-13

### Added

- `/update` queues updates for the poker PC, server or both, with durable
  acknowledgements and a pinned stable release. Offline PCs receive the request
  after reconnection and wait for PokerStars to close without another command.
  Telegram reports progress and confirmed results; storage/deployment handover
  is refused while an update is pending.
- Telegram checks releases at startup and daily, notifying once per newer
  version without installing automatically. `/update check` and the Info menu
  show versions and saved request status.

- Add durable, release-pinned update requests with per-installation helper
  exclusion, saved progress/results and recovery through the existing updater.
  Background helpers run independently of the installation's service owner.

### Changed

- Pull requests run CI; version tags run tests and vet before release builds,
  packaging and publication. Branch pushes no longer start a separate CI run,
  avoiding duplicate builds when pushing a branch and its release tag together.
- Reorganize the README around installation, everyday commands and updates,
  with a contents list and copyable PowerShell/Linux update instructions.
- Add `/help update` and Menu → Info → Updates in Telegram, with Telegram and
  terminal instructions for every installed role and both machines in split mode.

## v4.8 — 2026-11-12

### Added

- `--update` installs the latest stable GitHub release for the local role and CPU
  on Windows and Linux, preserving installation data and restarting an owner
  that was running. `--version` prints the embedded release version. Release
  assets now include raw executables and SHA-256 checksums for terminal updates.
  Windows collector/combined updates require PokerStars closed; active lock
  expiries are preserved. The new process confirms startup before success;
  a failed startup restores the previous executable.

### Fixed

- Windows terminal updates save a durable recovery journal and register an
  independent boot/minute recovery task before suspending normal recovery.
  Interrupted unconfirmed updates restore the previous executable and task
  state; durably confirmed updates retain the new image. Setup/uninstall cancels
  temporary update recovery before replacing or removing the installation.

- Elevated Windows updates wait only for their helper, allowing the terminal
  command to finish while a restarted foreground installation keeps running.

- Historical cash recovery keeps the latest saved collector timezone. Without a
  saved observation, recovery chooses the newest historical clock.

- Live collector protection status takes precedence over its saved copy, so a
  failed cache write cannot hide a confirmed lock or retain a cleared one.

- Cash recovery timer tests use controlled time and exact deadline assertions,
  avoiding false early-finalization failures when startup runs under load.

- Collector timezone observations survive server restarts, keeping offline
  statistics and lock displays on the last reported poker-PC clock.

- Offline hard-stop requests keep their original expiry through reconnects and
  server restarts. Status and hard-stop menus display a durable server copy,
  with offline and pending-PC-confirmation notes.

## v4.7 — 2026-11-06

### Fixed

- Windows setup suspends scheduled recovery before stopping the installation
  and keeps it suspended through Telegram setup and executable replacement.
  Completion or cancellation restores tasks that setup suspended.
- Combined-to-collector transfer refuses source preparation until hard-stop
  requests have durable collector confirmation, including protection triggered
  while finalizing cash. Failed preparation resumes collection and preserves
  the original protection request and expiry for acknowledgement and retry.
- Normal Windows uninstall removes recovery journals and transfer state along
  with player data, preventing old cash sessions from returning after reinstall.
  Silent uninstall retains the existing player-data preservation policy.

### Verification

- The full Go suite, vet, focused race checks, all eight cross-builds and Inno
  compilation passed. Native Windows verification passed the long-wait Telegram
  upgrade. Cancellation and uninstall checks remain unverified because Windows
  security blocked the disposable test installer on retry.

## v4.6 — 2026-11-05

### Added

- Manual and automatic hard stops accept positive whole durations in hours,
  days or weeks: `48`, `48h`, `2d` and `1w`. Overflowing durations are rejected;
  saving a duration leaves an active lock's expiry unchanged.
- `/status`, the hard-stop menu and trigger confirmations show expiry and
  remaining days, hours and minutes. Partial minutes round up; timestamps
  follow the poker PC's known timezone.
- Each successful PokerStars termination during a lock queues a Telegram
  closure notice with the original closure time and current lock status.
  Collector events, server acknowledgements and send receipts persist through
  reconnects and restarts. Replayed IDs are deduplicated; failed sends stay
  pending for existing reconnect/maintenance opportunities. Pending events
  block installation transfer. Delivery is at least once: a crash after a
  successful Telegram send but before its local receipt may duplicate a notice.

## v4.5 — 2026-11-05

### Added

- Windows combined-to-collector setup transfers history, player policy and
  unanswered tournament questions to a configured empty server over pinned TLS.
  Durable chunk acknowledgements, raw-row/ledger verification and saved receipts
  support interrupted retries. Source shutdown precedes replacement startup;
  destination Telegram polling stays in standby until cutover. Rollback restores
  only transfer-owned changes and refuses newly accepted destination work.
  Google credentials and each machine's storage/connection identity stay local.
  Failed transfer completion also returns a failing unattended installer status.

- Real watcher-to-SQLite checks compare combined channels and authenticated pinned
  TLS deployments, including exact records/IDs, alerts, bankroll and import-only
  collector-clock date windows.

- Branch and pull-request CI runs the full Go suite, vet and all eight supported
  Windows/Linux role and architecture cross-builds without release credentials.
  Packaging and publication remain tag-triggered.

### Fixed

- Controlled restarts and installation stops now request shutdown from the
  process owner: an installation-scoped event on Windows, termination signals
  on Linux. Accepted bot operations and uploads drain, pending cash is saved,
  and watcher, transport, worker, database and temporary-file cleanup completes
  before replacement startup. Active lock expiry is preserved. Windows stop
  helpers include collectors and no longer force-kill installation processes.
  Scoped owner events permit elevated installers to contact SYSTEM tasks.

- Split collectors keep active-lock enforcement running through server outages
  and reconnect themselves every 30 seconds, including when the server is down
  at boot. Original lock expiry and unsaved protection survive connection changes.
  Closing transport sessions releases blocked command readers and upload writers;
  owner cancellation also interrupts dialing and TLS handshake.

- Windows upgrades preserve notification modes, enabled flags, pairing settings
  and saved collector values across manual and Telegram setup paths. Existing
  config survives Telegram preseeding, and silent server setup honors message-box
  suppression instead of waiting at its completion dialog.

- Telegram reinstalls keep the saved chat ID and wait for contact from that chat;
  another sender cannot redirect setup. Fresh installs still detect their chat
  from the first message. Settings changed while setup waits are retained.

- Linux upgrades stage and atomically replace running executables, then restart
  the intended user service. Setup preserves a configured backend; fresh Linux
  Sheets choices start on SQLite so credentials and verified migration can be
  completed through the working bot.

- Server limits and schedules save while the poker PC is offline. Folder and
  screen-name edits queue durably and require PC validation and acknowledgement;
  replies explain why the PC must apply them. Newer edits survive older replies
  and lost acknowledgements. Invalid startup folders keep collection inactive
  while the connected collector accepts corrections and continues enforcement.
- Combined and split modes share collector-owned watcher replacement, including
  draining accepted old events and restoring previous settings after failure.
  Relative Windows folders use the active desktop user's home, with a full path
  required when no user can be identified. Atomic config updates preserve
  simultaneous server and collector field changes.

- Money uses integer USD cents throughout parsing, accounting, storage and
  hard-stop fingerprints. Extra fractional cents round up in magnitude at input;
  ledger verification is exact. Monetary names and persisted columns identify
  cent units, while Sheets and CSV still contain decimal dollar amounts.
  This unreleased version establishes the compatibility baseline.
- `/status` reads collector-confirmed protection state and uses the poker PC's
  clock. Confirmed effective lock expiry survives server restart without
  replacing it with a shorter request or reviving an acknowledged expired lock.
  Obsolete connections cannot update current protection or collection replies.
- Pending tournament questions retain their stored wall-clock digits when the
  server and poker PC use different timezones.

- Windows tasks share boot, power, execution-limit and failure-recovery settings
  across setup paths and roles. A repeating minute trigger keeps recovery
  available after failure attempts run out, while IgnoreNew preserves one process.

- Sheet and credential changes drain accepted collection and worker writes before
  restarting the correct service. Sheet changes refuse queued old-sheet writes
  and finish cash there first. Credentials stage and validate the replacement;
  invalid keys preserve the previous key and sheet, and failed restart helpers
  restore previous settings before resuming collection.

- Combined, collector and server services share bounded rotating file logs and
  discard logging if the file cannot open. Unexpected required bot or collector
  termination exits with failure so service-manager recovery can take effect.

- Active hard stops recheck PokerStars every second, and new locks wake an idle
  enforcement loop immediately. Idle checks remain every 30 seconds; rechecks
  preserve the original expiry and avoid launching taskkill when the game is closed.

- Cash tables finish after 2 minutes 30 seconds of quiet. Pending snapshots and
  activity times survive interruption; recovered files resynchronize without
  restarting an unchanged quiet period or duplicating a stored session.
- Hard-stop requests and collector receipts persist across restart and lost
  acknowledgements. Replaying the same trigger preserves its expiry, including
  after it has expired; distinct new financial triggers still enforce.
- Manual hard stops bypass storage work and remain responsive during blocked
  uploads. Existing locks enforce before combined-mode backend initialization.

- Cash corrections after backend migration recognize both historical session-ID
  formats and preserve the existing session and ledger IDs instead of appending
  another result. New cash rows use one shared identity calculation.

- Deposits and withdrawals use stable, namespaced operation IDs in both stores,
  exports, migration and durable Sheets fallback. Recovery reconciles remotely
  accepted writes before replay; equal intentional deposits stay distinct.
- Sheets recovery preserves newer tournament re-entry, cash and bounty corrections
  even with unchanged hand counts. Replay order is deterministic, and the bot's
  existing ticker requests worker-owned draining when idle. Replies distinguish
  recorded movements, durable local queueing and local save failures.

- Linux configuration restarts use the owning systemd user service rather than
  Windows restart commands. Setup and restart share the server installation
  identity; a manually launched process cannot restart another installation.

- Bot money movements and tournament answers share the file-processing worker;
  incoming updates, reminders and replies run on one bot event loop. Pending
  tournament queue changes use atomic config-owned updates and replacement.
- Storage migration requires the Windows collector to confirm PokerStars is
  closed. It drains pending file events, finalizes pending cash, copies on the
  worker and holds writes until restart or rollback. Failed cash persistence
  retains the pending snapshot and does not send a successful session summary.

- Split transport serializes complete command frames with reconnect lock replay.
  Replayed locks precede newer commands; replaced connections and listener
  shutdown release blocked uploads and close their owned sockets.

- Concurrent storage writes preserve ledger amounts and running totals. SQLite
  commits each session, tournament, bounty correction or money movement in one
  transaction; a failed ledger write rolls back the associated result changes.
  Sheets serializes complete mutation sequences, including fallback replay.
- Backend migration verifies destination records, stable IDs and independently
  summed ledger amounts, in addition to counts and bankroll. It detects altered
  amounts even when copied running totals match, while preserving partial
  tournaments, folded bounties and the documented Sheets date precision.
- Reject NaN and infinite amounts or thresholds before saving them. Both
  storage backends also validate numeric inputs before writes or fallback updates.
- Windows setup and uninstall stop tracker processes by their executable's
  installation directory instead of terminating every tracker installation.
  Early setup reads configuration and credentials from the selected directory.
- Windows setup, startup, restart and uninstall use matching task identities.
  Disposable builds can use separate tasks, installation folders and uninstall
  registry entries while production keeps its existing names.

## v4.4 - 2026-08-04

### Fixed

- **`/scan` no longer floods the Google Sheets quota.** On the Sheets backend a
  large backfill recorded one file at a time with no pacing, firing hundreds of
  API calls in seconds and blowing Google's per-user limit (60 reads/min and
  60 writes/min) — a real scan produced ~412 consecutive `429 Too Many Requests`
  errors, and a `/deposit` right after it failed with "Something went wrong"
  because the quota was still exhausted. Every Sheets call now passes through a
  rate limiter (~50 calls/min, small idle burst) at the single HTTP choke point,
  so a scan, a queued-write replay, and normal use all stay under quota. The
  write-ahead fallback still catches the occasional failed write, and can now
  actually drain instead of re-hitting the limit. A big first scan takes a few
  minutes and runs quietly; nothing is lost.

- **A failed `/deposit` or `/withdraw` is no longer silently lost** (Sheets
  backend). Deposits and withdrawals now use the same write-ahead fallback as
  session and tournament writes: if the Sheets write fails (a transient outage,
  a rate-limit spike), the entry is queued and replayed on the next successful
  write, with its running total recomputed so it still totals correctly.

## v4.3 - 2026-08-04

### Added

- **`/scan` — backfill from your PokerStars folders.** Records every cash session
  and tournament sitting in your hand-history and tournament-summary folders that
  isn't stored yet — handy right after a new install to seed your history. It
  records **silently**: no per-session summaries, no hard stops, no alerts.
  Tournaments that need an answer (a satellite's ticket-vs-cash, or a freeroll's
  buy-in) are skipped and counted — play or re-open those in live to record them.
  Safe to run more than once (already-stored sessions aren't duplicated); you get
  one message with the counts when it finishes. Works in both the all-local and
  split client/server builds. On the Google Sheets backend a large first scan can
  take a few minutes to fully sync (Sheets rate-limits writes) — data is never
  lost (the write-ahead fallback queues and replays it), and re-running `/scan`
  once it settles reports the full totals.

### Changed

- **Cash sessions are recorded once, when the session ends, instead of on every
  hand.** A cash session now writes to storage (its Cash Sessions row and its
  Bankroll Ledger entry) a single time, once the table has gone quiet for the
  session-end window — the same moment the post-session summary is sent, and the
  same way tournaments have always recorded. The ledger-based checks (downswing,
  losing streak, daily loss) and the post-session summary run at that point too.
  The **session-loss hard stop and its warning still run on every hand**, from
  the just-parsed session, so a session that's bleeding is still stopped
  mid-play. One consequence: `/status`, `/stats`, and `/lastsession` don't
  reflect a cash session until it ends (a few minutes after your last hand).

### Removed

- **The Time Analysis tab/table is gone.** It was never used. `/export` now
  sends three CSV files (cash sessions, tournaments, bankroll ledger) instead of
  four, and backend migration copies three data sets. On the SQLite backend the
  `time_analysis` table is dropped automatically on the next start. On the Google
  Sheets backend the physical "Time Analysis" tab is left untouched (the tracker
  simply stops writing to it) — delete it by hand if you want it gone.

### Fixed

- **A slow memory creep in the long-running service.** After the shift to
  recording cash sessions at session end, each cash table's quiet-period timer
  was left in an internal map once its session was written, so the map grew by
  one small entry per distinct hand-history file (a new one per table per day)
  for the life of the process. The timer is now dropped when its session ends, so
  the map stays bounded. No effect on stored data, alerts, or enforcement.

## v4.2 - 2026-08-01

### Changed

- **The client↔server connection drops a stalled, unauthenticated peer instead of
  waiting on it forever.** The server now closes any connection that completes the
  TLS handshake but fails to present its pairing token within a few seconds, so a
  peer that opens a socket and then goes silent can no longer tie up server
  resources. This matters most when the server runs on a public machine (a VPS):
  reading and writing were always gated by the token and the pinned certificate —
  a stranger still cannot read your data, inject sessions, or send commands — but
  the mere act of connecting is now bounded too.
- **The connection requires TLS 1.3.** Both ends are the tracker's own code, so the
  link now refuses anything older than the newest TLS version — no possibility of
  negotiating down to an older, weaker one.

## v4.1 - 2026-08-01

### Changed

- **The installer asks "Use Telegram?" first, and the Telegram path now sets up storage too.**
  Previously the installer asked your storage backend on its own page before the Telegram-or-manual
  choice. Now it asks how you want to set up first: pick **Telegram** and you choose everything —
  storage backend included — by chatting with the bot; pick **Manual** and the storage page (and the
  rest) stay in the installer as before. One fewer installer page when you use Telegram, and the
  storage question lives in one place per path instead of being asked on a native page you might not
  expect.
- **The Windows server installer now offers the same "configure from Telegram (recommended) vs set
  storage here now" choice the Linux server already had.** Choosing *from Telegram* stores your data
  in a local file to start (switch to Google Sheets anytime with `/storage`) and lets you configure
  storage, alerts, and rules from your phone after pairing — no storage decision needed at install
  time. The two server installers now behave the same.

### Fixed

- **The Windows installer builds again.** A line in the installer script began with `#13#10`, which
  Inno Setup reads as a preprocessor directive at the start of a line and rejects (`Unknown
  preprocessor directive`), aborting compilation of `PokerTracker-Setup.exe`. The line is
  rejoined so it no longer starts with `#`, and the installer compiles cleanly again.

## v4.0 - 2026-07-31

### Changed

- **One installer per OS, download-and-run — no CPU choice.** The Windows release
  is now a single `PokerTracker-Setup.exe` that carries both Intel/AMD and ARM
  builds and installs the matching one automatically (previously two separate
  per-CPU installers). The installer's role page gains a third option, **"Run a
  server on this PC"**, so a Windows server is set up from the same installer — it
  asks the same storage choice (Local file or Google Sheets) as the all-local
  install, and handles the certificate, pairing token, boot task, and connection
  string for you.
- **One-file Linux server installer.** The Linux server ships as
  `PokerTracker-Server-linux.tar.gz`; extract it (file manager or `tar xzf`) and
  run the single `PokerTracker-Server-linux` — it detects your CPU, installs the
  right build, and sets up the service. It opens a **setup window** on a desktop
  (falling back to a terminal on a headless box), replacing the previous
  extract-and-run-a-shell-script flow.
- **The Linux server no longer needs root to install.** It installs into your
  home folder and registers a per-user service (`systemctl --user`). The one step
  that needs a password — starting on boot without logging in — is now a single
  graphical prompt on a desktop (or one `sudo` in a terminal), and can be skipped
  (the server then runs while you're logged in).

## v3.8 - 2026-07-30

First public release of the optional split deployment. The pieces landed green across the
v3.5–v3.7 work; v3.8 is the release that ships them, plus the fixes and polish below.

### Added

- **Optional split deployment.** Run collection and storage on separate machines:
  `tracker-server` (stores your data, runs the Telegram bot, enforces the rules; Windows or
  Linux) and `tracker-client` (watches the PokerStars folders, streams file changes to the
  server, enforces hard-stop locks; Windows). They connect over one TLS connection the client
  dials to the server, authenticated by a pinned self-signed certificate and a shared token
  carried in a `tracker://host:port/token#fp=...` connection string the server prints at
  setup. The installer now opens with a role page — **"Run everything on this PC"** (the
  default, all-local, unchanged for existing users) vs **"Connect to a server"**. The server
  registers its own boot service with `tracker-server --install` (systemd on Linux, Task
  Scheduler on Windows). **The all-local build (`tracker`) is unchanged** — it's the same two
  roles wired together in one process.
- Faster hand-history parsing: a growing session file resumes from where the last parse left
  off instead of re-reading it from the top on every hand. The result is identical to a full
  parse; a rewritten or shortened file transparently re-parses from scratch.

### Fixed

- **Cross-timezone date windows in split mode.** The server now computes every date boundary
  (poker day, `/status`, `/stats`, the 30-day downswing, weekly/monthly summaries, and
  deposit/withdrawal timestamps) on the poker PC's wall clock, so a server running in another
  timezone reports the player's local poker day correctly and both storage backends timestamp
  transfers identically. The all-local build is unaffected.
- **Hard-stop lock delivery across reconnects.** A lock decided while the poker PC is briefly
  disconnected is now held and delivered when it reconnects, instead of being dropped
  (re-delivery is idempotent; an already-expired lock is not re-sent).

### Changed

- The split `tracker-server` and `tracker-client` keep their idle memory footprint small like
  the all-local build: the client caps tightly (it only watches files and enforces locks),
  the server keeps a lean idle floor with headroom for whole-tab `/export` and `/stats` reads.
  Runtime tuning only — no change to stored data, alerts, or enforcement.

## v3.7 - 2026-07-30

### Added

- **Optional split deployment (build-to-green; not yet released).** Two new binaries let you run collection
  and storage on separate machines: `tracker-server` (stores data, runs the Telegram bot, enforces the
  rules; Windows or Linux) and `tracker-client` (watches the PokerStars folders, streams file changes to the
  server, enforces hard-stop locks; Windows). They connect over one TLS connection the client dials out to
  the server, authenticated by a pinned self-signed certificate and a shared token bundled in a
  `tracker://host:port/token#fp=...` connection string the server prints at setup. Date windows on the
  server anchor to the poker PC's clock, so a server in another timezone still reports the player's local
  poker day. **The all-local build (`tracker`) is unchanged** — it's the same two roles wired in one process
  over an in-process link. Cross-machine networking and installers are still being verified; this entry
  covers the code landing, not a released feature.

### Changed

- The collector's per-file sent-offset map is now bounded the same way the server's parse-state map is
  (evict entries idle past a TTL once the map exceeds a cap), so a collector running for months without a
  restart can't grow it without limit. Internal only — no user-visible change; a wrongly-evicted file just
  re-sends whole once, which the server rebuilds from scratch.

## v3.6 - 2026-07-29

### Changed

- Internal restructuring toward the upcoming client/server split — no user-visible change. The one process
  is now organized into two roles connected by an in-process link: a **collector** (`internal/client`) that
  watches the PokerStars folders and sends each file's new bytes up, and a **server** (`internal/server`)
  that reconstructs the file, parses it, writes storage, evaluates the hard stop and alerts, and runs the
  Telegram bot. Message types live in `internal/transport`. The hard stop is now split too: `internal/hardstop`
  only *decides*, and enforcement (killing PokerStars, writing the lockfile) is carried out by the collector.
  All behavior — stored data, alerts, hard-stop locking, `/export` — is unchanged, verified by the existing
  end-to-end pipeline suite driving the real watcher → collector → server → sqlite path with no assertion
  changes.

## v3.5 - 2026-07-29

### Changed

- Hand-history files are now parsed **incrementally**. PokerStars appends one hand at a time and the
  watcher fires an event per hand, so the parser used to re-scan the entire growing file from the start on
  every hand — O(n²) work over a long session. The parser now carries per-file state (last byte offset plus
  the running aggregates) and, on each event, reads only the newly-appended bytes. Results are byte-for-byte
  identical to a full parse — verified by a test that grows every fixture one hand at a time and compares
  each step to a from-scratch parse, plus a dev-only sweep over 158 real hand histories (cash, PLO, HORSE,
  tournaments). The optimization is self-healing: if a file is ever rewritten rather than appended to, it
  transparently falls back to a full re-parse. No change to any stored value, alert, or the tournament
  summary parser. (Foundation for the upcoming client/server split, where the same offset lets the collector
  send only new bytes over the network.)

## v3.4 - 2026-07-29

### Changed

- Telegram error messages are now plain-language and no longer flood. Previously every internal failure
  was force-forwarded to Telegram as a raw developer log line (`⚠️ updating tournament hand stats err=…`),
  so a brief network hiccup could spray a dozen cryptic messages. Errors now go to `tracker.log` (added in
  v3.3); Telegram gets only the few things you can actually act on, in readable form:
  - A short Sheets outage now sends **one** "💔 Sheets briefly unreachable — your results are saved
    locally and I'll sync them automatically when it's back," instead of one raw error per hand. The
    existing "✅ Synced N" still confirms recovery. (The 30-minute heartbeat only catches outages that are
    still going when it samples; this covers the short blips it would miss.)
  - The connectivity heartbeat no longer tacks a raw Go error string onto its "💔 Sheets unreachable"
    message.
  - Hard stop alerts name the reason in words ("Session loss limit reached") instead of the internal key
    (`session_loss_buyins`).
  - If a poker file shows up before your screen name is configured, you get one clear prompt to set it
    (via /menu → Setup → Screen name) rather than a repeated raw skip message.
  - If file watching stops unexpectedly, you get one plain notice to restart.

## v3.3 - 2026-07-29

### Added

- Local log file. The background service now writes to `tracker.log` (next to `config.json`), so you can
  see the actual errors and what the tracker was doing — previously the only window into failures was
  Telegram, and everything below error level was discarded entirely. The log captures every error in full
  technical detail plus a handful of milestones (service start, watcher start/restart, hard stop triggered,
  backend migration, screen-name set at runtime). It's size-capped at 5 MB with a single `tracker.log.old`
  rollover, so it never grows without bound and survives restarts. Telegram behaviour is unchanged in this
  release — errors still go there as before, now also on disk.

## v3.2 - 2026-07-25

### Fixed

- Freeroll / Kick-Off tournaments (no buy-in line in the summary) were silently dropped — including the real
  knockout-bounty cash they pay out, which never reached your bankroll, `/status`, `/stats`, or `/export`.
  They're now recorded: the tracker asks, per tournament, whether you entered **🆓 Free** (won your way in) or
  **💵 paid** (enter the amount), then logs the row with the bounty folded in. The question re-sends every 30
  minutes until answered, like the satellite/ticket prompt.

### Added

- Sheets connectivity heartbeat: on a Sheets-backed install, going unreachable now sends a Telegram message
  ("💔 Sheets unreachable since HH:MM"), repeated every 30 minutes while still down, with one "💓 Sheets
  reachable again" message on recovery. Silent while healthy — no message unless something's actually wrong.
- Sync confirmation: once a write that failed and got queued locally (`sheets_fallback.json`) successfully
  replays, a "✅ Synced N queued write(s) to Sheets" message confirms it — previously that queue drained
  silently with no way to tell it had recovered.

### Changed

- Telegram error messages for a failed cash session write, tournament write, hand stats update, or
  stake-change check now include the date, stake, and session ID (or tournament ID) of the specific record
  affected, instead of just the raw API error.

### Internal

- Test suite hardened against silent regressions: added an end-to-end suite that drives the real file-watcher
  → worker → local database with committed sample hand-history/summary files and checks the resulting
  bankroll, ledger, and alerts. Test fixtures are now committed (anonymized) so the suite runs on any
  checkout, and no real screen name or tournament ID remains in the source.

## v3.1 - 2026-07-23

### Changed

- Turning off an alert or hard-stop threshold now **keeps its number** instead of erasing it. Each threshold
  has an on/off switch: off stops it firing but remembers the value, so you can switch it back on from the
  menu without retyping. A set-but-off threshold shows **Turn on**; turning a hard stop off asks for
  confirmation first (it's a safety rule) and explains what it protects.
- Menu polish: the button to close a menu now reads **Done** (was Cancel), and a threshold's screen keeps a
  stable button order (Change value, then the on/off toggle) instead of the two swapping places between
  states.
- Release workflow's `build` job now runs on `ubuntu-latest` instead of `windows-latest`. The
  `go build GOOS=windows` cross-compile step never needed a Windows host; this removes one of the two slow
  Windows-runner boots from the release pipeline. The `installer` job stays on `windows-latest` since Inno
  Setup requires it.

## v3.0 — 2026-07-23

### Added

- Notification controls for the always-on messages. Each result summary — cash session, tournament, weekly,
  and monthly — now takes a mode: send **every** one, only **wins**, only **losses**, or **off**. The
  stake-change note can be switched off too. Set them in the new **`/notify`** menu (Summaries + Alerts); all
  default to the previous always-on behavior. The threshold warning alerts are unaffected — those already only
  fire on a loss.

### Changed

- New `/menu` command — one grouped hub for everything: Setup (paths, schedule, screen name, storage, and on
  Sheets installs sheet/credentials), Notifications, Hard stop, Info (status, last session, stats, export),
  Money (deposit, withdraw), and Help. Drill in and tap Back to step out. Every item is still its own command,
  and `/start` now opens this menu.
- The `/paths`, `/alerts`, `/hardstop`, and `/schedule` settings menus are now cascading, BotFather-style: one
  message you drill into and back out of, with a Back button and no more Done. Each alert/hard-stop threshold
  has its own screen where you can change it or **turn it off** (clearing the value) — previously there was no
  way to unset one from the menu. The `/paths` watcher restart and the hard-stop "set a duration" guard are
  preserved (the guard now warns when you leave the hard-stop menu). The old forced paths→alerts→hard
  stop→schedule wizard is gone.
- Migrating a local-file install to Google Sheets with `/storage sheets` no longer errors when there's no
  service-account key on the machine — it prompts you to upload the `google_service_account.json` right there
  and continues the migration once you do.

## v2.9 — 2026-07-22

### Changed

- The per-hand evaluation path fetches its data once per file event instead of once per check: the Bankroll
  Ledger was being downloaded up to six times and the Tournaments tab twice for every single hand (hard stop
  checks and their alert twins each fetched their own identical copy), which with several tables open could
  brush the Google Sheets per-minute request quota. Both backends now do one ledger read and at most one
  tournaments read per hand; `config.json` is likewise read once per event instead of ~7 times. Alert
  messages, hard stop decisions, and stored rows are unchanged.
- The Sheets ledger-cascade update no longer re-reads a cell it already fetched, saving one API call on every
  hand after a session's first.

### Fixed

- CLAUDE.md claimed the cash post-session summary waits 10 minutes of table quiet; the code says 5. Corrected
  the doc to match the code.

## v2.8 — 2026-07-22

Fixes from a code review of the v2.6/v2.7 changes.

### Fixed

- A satellite answered "used a ticket" could be asked about again on a stray file event (its recorded $0
  buy-in never matched the file's real buy-in), and a second "paid cash" answer would have overwritten the
  correct record with a cash loss. Ticket-resolved tournaments are now correctly recognized as already
  handled.
- Re-entering a satellite while its ticket/cash question was still unanswered silently discarded the re-entry:
  the rewritten summary was dropped as a duplicate and the eventual answer recorded only the first bust's
  buy-in. The queued tournament now updates in place, so the answer records the full amount.
- Buy-in comparison in duplicate detection now uses a half-cent tolerance instead of exact float equality,
  which could permanently mis-classify re-entry tournaments on the Google Sheets backend.
- Amounts with thousands separators (e.g. a `$12,500.00` prize pool) were silently truncated at the comma
  (parsed as `$12`); commas inside numbers are now handled.
- A tag with no matching CHANGELOG section now fails the release job instead of publishing a release with a
  placeholder description.

### Changed

- The duplicate check reads one tournament row (new `GetTournamentByID` point lookup) instead of the entire
  tournament history on every file event.
- One shared signed-money formatter across `/stats`, the config flows, and the post-session/post-tournament
  alerts.

## v2.7 — 2026-07-21

### Fixed

- Re-entry tournaments were recorded only at the first bust and then frozen. PokerStars overwrites the
  tournament summary each time you bust an entry, and the duplicate-detection guard skipped every rewrite
  after the first — so the extra re-entry buy-ins were never counted (a three-entry $3.30 tournament recorded
  as −$1.10). Re-entry rewrites now update the tournament row, ledger, and bankroll in place.

### Added

- Re-entry tournaments send one corrected post-session alert per bust, with a line naming how many times you
  re-entered and the total number of entries.

## v2.6 — 2026-07-21

### Fixed

- Satellite/qualifier detection now fires on a ticket-denominated prize pool (e.g. a Power Path
  `$1.00 … Ticket` pool). A satellite you busted out of before any seat was decided still prompts the
  ticket-vs-cash question instead of being silently booked as a cash loss.

### Added

- Parser test coverage across every played format — NLHE, PLO, HORSE, 8-Game, Razz, 2-7 Single Draw, All-In
  Poker cash, and PKO/bounty — confirming the money fields parse correctly. (VPIP/PFR remain
  Hold'em/Omaha-only.)

## v2.5 — 2026-07-20

### Added

- Tournament re-entries, rebuys, and add-ons are parsed as a single summed total buy-in.
- Satellite detection from the summary's header/title line.

### Changed

- Renamed `LICENSE` to `LICENSE.md` so GitHub renders it.

## v2.4 — 2026-07-17

### Added

- `/storage` command to migrate all data between the Google Sheets and local SQLite backends.
- Program icon embedded in `tracker.exe` and the installer.

### Fixed

- Read date cells formatted as dates in Google Sheets, not only plain text.

## v2.3 — 2026-07-16

### Fixed

- Wired up alerts that were not firing, and corrected the date-window boundaries used by the stats commands.

### Changed

- Shrank the release binary by ~44%.

## v2.2 — 2026-07-15

### Added

- Write-ahead fallback for the Sheets backend, so a write survives a transient Google API failure and is
  flushed later.

## v2.1 — 2026-07-15

### Changed

- Accept a comma as the decimal separator in bot amount inputs (e.g. `/deposit 10,50`).
- Publish separate x64 and arm64 installers, with smaller binaries.

## v2.0 — 2026-07-15

### Added

- Local **SQLite** storage backend as an alternative to Google Sheets, chosen at install time — pure-Go, needs
  no Google credentials.
- `/export` command — all data as CSV, byte-identical on both backends.
- Backend-selection page in the installer.

### Changed

- README rewritten around the dual-backend design; adopted the PolyForm Strict license.

### Fixed

- `tracker.db` no longer survives a manual uninstall.

_(The v1.6–v1.9 tags were incremental milestones on the way to v2.0: extracting a shared storage interface,
adding the SQLite backend, backend selection, tournament VPIP/PFR, and SQLite schema migration.)_

## v1.5 — 2026-07-14

### Changed

- Cash-session summary batched into one Telegram message per session instead of one per hand.

### Fixed

- Task Scheduler service now starts reliably after a real PC restart.

### Removed

- Dead, never-written Google Sheets tabs.

## v1.4 — 2026-07-14

### Fixed

- Cash sessions upsert a single row per session instead of appending a new Sheets row on every hand.

## v1.3 — 2026-07-14

### Fixed

- Installer preserves `config.json` across reruns and skips already-answered setup pages on an upgrade.

## v1.2 — 2026-07-14

### Fixed

- Consecutive-losses hard stop no longer fails to fire when a deposit or withdrawal sits next to the losing
  streak.

### Added

- Unit, module, and initialization test coverage across the internal packages.

## v1.1 — 2026-07-13

### Added

- Periodic re-enforcement that keeps PokerStars closed for the full duration of an active hard-stop lock.

### Fixed

- `/sheet` sheet-switch self-restart no longer leaves the service dead; suppressed a console flash on restart.

## v1.0 — 2026-07-13

First public release. Watches PokerStars hand-history and tournament-summary files, records cash and
tournament results to Google Sheets, and enforces configurable loss-limit **hard stops** that close PokerStars
— all controlled through a Telegram bot with post-session alerts, satellite/ticket detection, weekly and
monthly recaps, and a Windows installer with Task Scheduler autostart.

_(The v0.1–v0.9 tags were internal build-phase milestones during initial development — parsers, config,
watcher, bot, hard stop, and the setup wizard — and are not itemized here.)_
