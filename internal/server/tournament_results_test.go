package server

import (
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vit-ui/self-tracker/internal/config"
	"github.com/vit-ui/self-tracker/internal/money"
	"github.com/vit-ui/self-tracker/internal/parsers"
	"github.com/vit-ui/self-tracker/internal/sqlitestore"
	"github.com/vit-ui/self-tracker/internal/storage"
	"github.com/vit-ui/self-tracker/internal/transport"
)

const rounderID = "9900000200"

func rounderHistory(hands int, terminal string) []byte {
	var history strings.Builder
	for i := 1; i <= hands; i++ {
		fmt.Fprintf(&history, "PokerStars Hand #%d: Tournament #%s, $0.98+$0.12 USD Hold'em No Limit - Level I (10/20) - 2025/02/10 22:00:00 ET\n", 990000020000+i, rounderID)
		history.WriteString("Dealt to AnonHero01 [As Ad]\n")
		if i == hands {
			history.WriteString(terminal)
		}
		history.WriteString("*** SUMMARY ***\nTotal pot 30\n\n")
	}
	return []byte(history.String())
}

func TestTournamentRecoveryRounderFileAndFolderScan(t *testing.T) {
	for _, test := range []struct {
		name                  string
		file                  bool
		awards                string
		bountyCents, netCents money.Cents
	}{
		{"folder", false, "", 0, 451},
		{"file", true, "", 0, 451},
		{"progressive", false, "Seat 1: AnonHero01 (5000 in chips, $0.36 bounty)\nAnonHero01 wins $0.18 for eliminating AnonOpponent01 and their own bounty increases by $0.18 to $0.54\n", 18, 469},
		{"multiple bounties", true, "AnonHero01 wins the $1.11 bounty for eliminating AnonOpponent01\nAnonHero01 wins the $9.66 bounty for eliminating AnonOpponent02\nAnonHero01 wins the $1.11 bounty for eliminating AnonOpponent03\nAnonOpponent04 wins the $0.30 bounty for eliminating AnonHero01\n", 1188, 1639},
		{"opponent bounty", false, "AnonOpponent01 wins the $0.32 bounty for eliminating AnonHero01\n", 0, 451},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			store, err := sqlitestore.NewStore(filepath.Join(root, "tracker.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			alerts := make(chan string, 10)
			worker, link, stop := runRecoveredWorkerWithAlerts(t, store, filepath.Join(root, "config.json"), 150*time.Second, alerts)
			defer stop()
			history := rounderHistory(174, test.awards+"AnonHero01 finished the tournament in 5th place and received $5.61.\n")
			scan := func() string {
				reply := make(chan storage.OperationResult, 1)
				if test.file {
					worker.Operations <- storage.Operation{ScanPath: "rounder.txt", Reply: reply}
					cmd := <-link.Commands
					if cmd.Kind != transport.CommandScanFile {
						t.Fatalf("unexpected command %+v", cmd)
					}
					link.Uploads <- transport.Upload{Scan: &transport.ScanChunk{RequestID: cmd.RequestID, ScreenName: "AnonHero01", Bytes: history, Done: true}}
					result := <-reply
					if result.Err != nil || result.Scan.TournamentHistories != 1 {
						t.Fatalf("scan result %+v", result)
					}
					return result.Scan.String()
				} else {
					link.Uploads <- transport.Upload{Type: transport.ImportStart}
					link.Uploads <- transport.Upload{Type: "cash", FileID: "scan/rounder.txt", Bytes: history, ScreenName: "AnonHero01", Import: true}
					link.Uploads <- transport.Upload{Type: transport.ImportDone}
					report, ok := waitForString(t, alerts, time.Second)
					if !ok {
						t.Fatal("missing folder scan report")
					}
					return report
				}
			}
			if report := scan(); !strings.Contains(report, storage.ScanReviewLabel) {
				t.Fatalf("scan report missing confirmation action: %s", report)
			}
			path := filepath.Join(filepath.Dir(worker.configPath), "pending_tournaments.json")
			pending, err := config.LoadPendingTournaments(path)
			if err != nil || len(pending) != 1 || pending[0].QuietUntil != nil || !pending[0].Historical || pending[0].Recovery == nil {
				t.Fatalf("pending = %+v, %v", pending, err)
			}
			finish := pending[0].Recovery
			if finish.TotalCostCents != nil || finish.PayoutCents == nil || *finish.PayoutCents != 561 || pending[0].BountyCents == nil || *pending[0].BountyCents != test.bountyCents {
				t.Fatalf("pending = %+v, %v", pending, err)
			}
			if _, found, err := store.GetTournamentByID(rounderID); found || err != nil {
				t.Fatalf("tournament posted before confirming a total cost: found %v, %v", found, err)
			}
			answer := storage.TournamentAnswer{TournamentID: rounderID, HandID: pending[0].Recovery.HandID, Reason: config.PendingMissingResult, TotalCostCents: 110}
			reply := make(chan storage.OperationResult, 1)
			worker.Operations <- storage.Operation{TournamentAnswer: &answer, Reply: reply}
			if got := <-reply; got.Err != nil || !got.Found || got.NetCents != test.netCents || got.BountyCents != test.bountyCents {
				t.Fatalf("confirmation = %+v, want %s", got, test.netCents)
			}
			if report := scan(); strings.Contains(report, storage.ScanReviewLabel) {
				t.Fatalf("repeat scan asked about verified result: %s", report)
			}
			select {
			case msg := <-alerts:
				t.Fatalf("unexpected historical recovery alert: %s", msg)
			default:
			}
			got, found, err := store.GetTournamentByID(rounderID)
			if err != nil || !found || got.FinishPos != 5 || strings.HasSuffix(got.Type, parsers.KnockoutSuffix) != (test.awards != "") || got.TotalPlayers != 0 || got.Hands == nil || *got.Hands != 174 || got.ResultSource != parsers.TournamentSourceConfirmed {
				t.Fatalf("tournament = %+v, found %v, err %v", got, found, err)
			}
			rows, err := store.GetLedgerEntriesSince(time.Time{})
			if err != nil || len(rows) != 1 || rows[0].AmountCents != test.netCents || rows[0].RunningTotalCents != test.netCents {
				t.Fatalf("ledger = %+v, %v", rows, err)
			}
		})
	}
}

func TestTournamentRecoveryRestartAndLateSummary(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "config.json")
	pendingPath := filepath.Join(root, "pending_tournaments.json")
	db, err := sqlitestore.NewStore(filepath.Join(root, "tracker.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	alerts := make(chan string, 10)
	_, link, stop := runRecoveredWorkerWithAlerts(t, db, configPath, time.Hour, alerts)
	history := rounderHistory(2, "AnonHero01 finished the tournament in 5th place and received $5.61\nAnonHero01 paid a total of $1.10 in entry fees\n")
	link.Uploads <- transport.Upload{Type: "cash", FileID: "live/rounder.txt", ScreenName: "AnonHero01", Bytes: history}
	pending := waitTournamentQueue(t, pendingPath, func(entries []config.PendingTournament) bool {
		return len(entries) == 1 && entries[0].QuietUntil != nil
	})
	stop()
	at := time.Now().Add(-time.Second)
	pending[0].QuietUntil = &at
	if err := config.SavePendingTournaments(pendingPath, pending); err != nil {
		t.Fatal(err)
	}
	_, link, stop = runRecoveredWorkerWithAlerts(t, db, configPath, time.Hour, alerts)
	defer stop()
	awaitBankroll(t, db, 451, time.Second)
	if msg, ok := waitForString(t, alerts, time.Second); !ok || !strings.Contains(msg, "Finish: 5th\n") {
		t.Fatalf("recovered summary = %q", msg)
	}
	equivalent := fmt.Sprintf("PokerStars Tournament #%s, Hold'em No Limit\nBuy-In: $0.98/$0.12 USD\n18 players\nTournament started 2025/02/09 21:00:00 ET\n  5: AnonHero01 (Brazil), $5.61 (36%%)\n", rounderID)
	link.Uploads <- transport.Upload{Type: "tournament", FileID: "live/summary.txt", ScreenName: "AnonHero01", Bytes: []byte(equivalent)}
	if msg, ok := waitForString(t, alerts, 100*time.Millisecond); ok {
		t.Fatalf("equivalent summary repeated the alert: %s", msg)
	}
	secondID := "9900000201"
	second := parsers.Tournament{Date: time.Date(2025, 2, 10, 22, 0, 0, 0, time.UTC), TournamentID: secondID, Type: "mtt", FinishPos: 5, BuyInCents: 110, NetCents: 0, ResultSource: parsers.TournamentSourceHistory}
	if _, err := db.AppendTournament(second); err != nil {
		t.Fatal(err)
	}
	if err := db.AppendLedgerEntry("deposit", 200, time.Now(), "money:after-tournament"); err != nil {
		t.Fatal(err)
	}
	official := fmt.Sprintf("PokerStars Tournament #%s, Hold'em No Limit\nBuy-In: $0.98/$0.12 USD\n18 players\nTotal Prize Pool: $17.64 USD\nTournament started 2025/02/09 21:00:00 ET\n  4: AnonHero01 (Brazil), $2.00 (36%%)\n", secondID)
	link.Uploads <- transport.Upload{Type: "tournament", FileID: "live/summary.txt", ScreenName: "AnonHero01", Bytes: []byte(official)}
	awaitBankroll(t, db, 741, time.Second)
	snapshot, err := db.ExportSnapshot()
	if err != nil || len(snapshot.Tournaments) != 2 || len(snapshot.Ledger) != 3 {
		t.Fatalf("snapshot = %+v, %v", snapshot, err)
	}
	row := snapshot.Tournaments[0]
	ledger := snapshot.Ledger
	if row.ResultSource != parsers.TournamentSourceSummary || row.TotalPlayers != 18 || row.FinishPos != 5 || *row.Hands != 2 ||
		ledger[0].AmountCents != 451 || ledger[0].RunningTotalCents != 451 || ledger[1].RunningTotalCents != 541 ||
		ledger[2].RunningTotalCents != 741 || snapshot.Tournaments[1].FinishPos != 4 ||
		!ledger[0].Date.Equal(time.Date(2025, 2, 9, 21, 0, 0, 0, time.UTC)) {
		t.Fatalf("corrected snapshot = %+v", snapshot)
	}
}

func TestTournamentRecoveryFailedWriteHasNoResultEffects(t *testing.T) {
	root := t.TempDir()
	db, err := sqlitestore.NewStore(filepath.Join(root, "tracker.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	at := time.Date(2025, 2, 10, 22, 0, 0, 0, time.UTC)
	if err := db.AppendLedgerEntry("deposit", math.MaxInt64, at, "money:overflow-setup"); err != nil {
		t.Fatal(err)
	}
	alerts := make(chan string, 10)
	s := &Server{store: db, configPath: filepath.Join(root, "config.json"), alertChan: alerts}
	r := tournamentResults{server: s, fired: map[string]bool{}, enforce: func(string, int, string) { t.Error("enforced after failed write") }}
	tt := parsers.Tournament{Date: at, TournamentID: rounderID, Type: "mtt", FinishPos: 5, BuyInCents: 110, NetCents: 451}
	if result := r.write(tt, parsers.Tournament{}, false, false); result.Err == nil {
		t.Fatal("overflow should make the result write fail")
	}
	select {
	case msg := <-alerts:
		t.Errorf("unexpected message after failed result write: %s", msg)
	default:
	}
	rows, err := db.GetLedgerEntriesSince(time.Time{})
	if err != nil || len(rows) != 1 || rows[0].RunningTotalCents != money.Cents(math.MaxInt64) {
		t.Fatalf("ledger after failure = %+v, %v", rows, err)
	}
	if _, found, err := db.GetTournamentByID(rounderID); err != nil || found {
		t.Fatalf("result row was written despite ledger failure: %v, %v", found, err)
	}
}

func waitTournamentQueue(t *testing.T, path string, match func([]config.PendingTournament) bool) []config.PendingTournament {
	t.Helper()
	until := time.Now().Add(time.Second)
	for {
		pending, err := config.LoadPendingTournaments(path)
		if err != nil {
			t.Fatal(err)
		}
		if match(pending) {
			return pending
		}
		if time.Now().After(until) {
			t.Fatalf("unexpected pending tournaments: %+v", pending)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestTournamentResumeInvalidatesFinishAndSummaryWinsScan(t *testing.T) {
	store, link, worker := startTestServer(t)
	path := filepath.Join(filepath.Dir(worker.configPath), "pending_tournaments.json")
	history := rounderHistory(2, "AnonHero01 finished the tournament in 5th place and received $5.61\n")
	link.Uploads <- transport.Upload{Type: "cash", FileID: "live/rounder.txt", ScreenName: "AnonHero01", Bytes: history}
	waitTournamentQueue(t, path, func(entries []config.PendingTournament) bool { return len(entries) == 1 })
	resumed := rounderHistory(3, "")
	link.Uploads <- transport.Upload{Type: "cash", FileID: "live/rounder.txt", ScreenName: "AnonHero01", Bytes: resumed}
	waitTournamentQueue(t, path, func(entries []config.PendingTournament) bool { return len(entries) == 0 })
	official := fmt.Sprintf("PokerStars Tournament #%s, Hold'em No Limit\nBuy-In: $0.98/$0.12 USD\n20 players\nTournament started 2025/02/10 22:00:00 ET\n  6: AnonHero01 (Brazil), $3.00 (36%%)\n", rounderID)
	link.Uploads <- transport.Upload{Type: transport.ImportStart}
	link.Uploads <- transport.Upload{Type: "cash", FileID: "folder/rounder.txt", ScreenName: "AnonHero01", Import: true, Bytes: history}
	link.Uploads <- transport.Upload{Type: "tournament", FileID: "folder/summary.txt", ScreenName: "AnonHero01", Import: true, Bytes: []byte(official)}
	link.Uploads <- transport.Upload{Type: transport.ImportDone}
	awaitBankroll(t, store, 190, time.Second)
	result, found, err := store.GetTournamentByID(rounderID)
	if err != nil || !found || result.FinishPos != 6 || result.ResultSource != parsers.TournamentSourceSummary {
		t.Fatalf("official summary did not win: %+v, %v, %v", result, found, err)
	}
}

func TestTournamentDeadlineSurvivesDeploymentTransfer(t *testing.T) {
	target := startTransferTarget(t, t.TempDir())
	var payload storage.DeploymentPayload
	if err := json.Unmarshal(deploymentBody(t), &payload); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2025, 2, 10, 22, 0, 0, 0, time.UTC)
	until := time.Now().Add(-time.Second)
	costCents, payoutCents := money.Cents(110), money.Cents(561)
	payload.Pending = append(payload.Pending, config.PendingTournament{
		Tournament: parsers.Tournament{Date: at, TournamentID: rounderID, Type: "mtt", FinishPos: 5, ResultSource: parsers.TournamentSourceHistory, ResultHandID: "990000030001"},
		Reason:     config.PendingMissingResult, QuietUntil: &until, Historical: true,
		Recovery: &parsers.TournamentFinish{Position: 5, HandID: "990000030001", At: at, TotalCostCents: &costCents, PayoutCents: &payoutCents},
	})
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	id := "tournament-deadline-transfer"
	conn, _ := connectDeployment(t, target, id, raw)
	sendDeployment(t, conn, id, raw, 0)
	for _, kind := range []string{transport.TransferVerify, transport.TransferActivate} {
		if reply := transferExchange(t, conn, transport.TransferRequest{Kind: kind, ID: id}); reply.Error != "" {
			t.Fatalf("transfer %s: %+v", kind, reply)
		}
	}
	awaitBankroll(t, target.store, 233, time.Second)
	rec, found, err := target.store.GetTournamentByID(rounderID)
	if err != nil || !found || rec.ResultSource != parsers.TournamentSourceHistory || rec.NetCents != 451 {
		t.Fatalf("recovery after transfer = %+v, %v, %v", rec, found, err)
	}
}

func TestMixedFileOfficialSummarySupersedesPendingRecovery(t *testing.T) {
	store, link, worker := startTestServer(t)
	path := filepath.Join(filepath.Dir(worker.configPath), "pending_tournaments.json")
	history := rounderHistory(2, "AnonHero01 finished the tournament in 5th place and received $5.61\n")
	link.Uploads <- transport.Upload{Type: "cash", FileID: "live/rounder.txt", ScreenName: "AnonHero01", Bytes: history}
	waiting := waitTournamentQueue(t, path, func(entries []config.PendingTournament) bool {
		return len(entries) == 1 && entries[0].QuietUntil == nil
	})
	official := fmt.Sprintf("PokerStars Tournament #%s, Hold'em No Limit\nBuy-In: $0.98/$0.12 USD\n20 players\nTournament started 2025/02/10 22:00:00 ET\n  6: AnonHero01 (Brazil), $3.00 (36%%)\n", rounderID)
	reply := make(chan storage.OperationResult, 1)
	worker.Operations <- storage.Operation{ScanPath: "mixed.txt", Reply: reply}
	request := <-link.Commands
	link.Uploads <- transport.Upload{Scan: &transport.ScanChunk{
		RequestID: request.RequestID, Bytes: append(history, official...), ScreenName: "AnonHero01", Done: true,
	}}
	result := <-reply
	if result.Err != nil || result.Scan.Tournaments != 1 || result.Scan.MissingResults != 0 || result.Scan.TournamentHistories != 1 {
		t.Fatalf("mixed file scan = %+v", result)
	}
	answer := storage.TournamentAnswer{
		TournamentID: rounderID, HandID: waiting[0].Recovery.HandID, Reason: config.PendingMissingResult, TotalCostCents: 110,
	}
	worker.Operations <- storage.Operation{TournamentAnswer: &answer, Reply: reply}
	if result := <-reply; result.Err != nil || result.Found {
		t.Fatalf("superseded answer accepted: %+v", result)
	}
	ledger, err := store.GetLedgerEntriesSince(time.Time{})
	if err != nil || len(ledger) != 1 || ledger[0].AmountCents != 190 {
		t.Fatalf("ledger = %+v, %v", ledger, err)
	}
}

func TestConfirmedKnockoutReceipt(t *testing.T) {
	root := t.TempDir()
	store, err := sqlitestore.NewStore(filepath.Join(root, "tracker.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	worker, _, stop := runRecoveredWorkerWithAlerts(t, store, filepath.Join(root, "config.json"), time.Hour, make(chan string, 10))
	defer stop()
	if err := store.UpdateTournamentHandStats(rounderID, 15, 10, 30, 125, true); err != nil {
		t.Fatal(err)
	}
	bountyCents, payoutCents := money.Cents(125), money.Cents(300)
	pending := config.PendingTournament{Reason: config.PendingMissingResult, Historical: true, BountyCents: &bountyCents, Tournament: parsers.Tournament{TournamentID: rounderID, Date: time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC), ResultHandID: "90001", Type: "mtt", FinishPos: 1}, Recovery: &parsers.TournamentFinish{HandID: "90001"}}
	if err := config.SavePendingTournaments(filepath.Join(root, "pending_tournaments.json"), []config.PendingTournament{pending}); err != nil {
		t.Fatal(err)
	}
	answer := storage.TournamentAnswer{Reason: config.PendingMissingResult, TournamentID: rounderID, HandID: "90001", TotalCostCents: 250, PayoutCents: &payoutCents}
	for _, first := range []bool{true, false} {
		reply := make(chan storage.OperationResult, 1)
		worker.Operations <- storage.Operation{TournamentAnswer: &answer, Reply: reply}
		got := <-reply
		if got.Err != nil || got.Found != first || first && (got.BountyCents != 125 || got.NetCents != 175) {
			t.Fatal(got)
		}
	}
	rows, err := store.GetLedgerEntriesSince(time.Time{})
	if err != nil || len(rows) != 1 || rows[0].AmountCents != 175 {
		t.Fatal(rows, err)
	}
}

func TestMTTReentryReplacesEarlierBust(t *testing.T) {
	const hand = "PokerStars Hand #%d: Tournament #9900000200, $0.98+$0.12 USD Hold'em No Limit - Level I (50/100) - 2025/02/10 22:00:00 ET\nTable '9900000200 7' 8-max Seat #2 is the button\nSeat 1: AnonHero01 (5000 in chips)\nDealt to AnonHero01 [As Ad]\nAnonHero01: calls 5000 and is all-in\nAnonHero01 finished the tournament%s\n*** SUMMARY ***\n"
	const summary = "PokerStars Tournament #9900000200, No Limit Hold'em\nBuy-In: $0.98/$0.12 USD\n286 players\nTournament started 2025/02/10 21:00:00 ET\n"
	history := transport.Upload{Type: "cash", FileID: "scan/hands.txt", Import: true, ScreenName: "AnonHero01", Bytes: []byte(fmt.Sprintf(hand, 9900000201, "") + fmt.Sprintf(hand, 9900000202, " in 114th place"))}
	early := transport.Upload{Type: "tournament", FileID: "scan/summary.txt", Import: true, ScreenName: "AnonHero01", Bytes: []byte(summary + "  173: AnonHero01 (Brazil), \nYou finished the tournament (eliminated at hand #9900000201).\n")}
	final := early
	final.Bytes = []byte(summary + "  114: AnonHero01 [2] (Brazil), $3.00 (1%)\nYou made 1 re-entries for a total of $1.10.\nYou finished in 114th place (eliminated at hand #9900000202).\n")
	for _, tc := range []struct {
		name    string
		uploads []transport.Upload
	}{
		{"history only", []transport.Upload{history}},
		{"history first", []transport.Upload{history, early}},
		{"summary first", []transport.Upload{early, history}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			store, err := sqlitestore.NewStore(filepath.Join(root, "tracker.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			alerts := make(chan string, 10)
			_, link, stop := runRecoveredWorkerWithAlerts(t, store, filepath.Join(root, "config.json"), time.Second, alerts)
			defer stop()
			for _, batch := range [][]transport.Upload{tc.uploads, {early}, {history, early}} {
				if report := feedImport(t, link, alerts, batch...); strings.Contains(report, storage.ScanReviewLabel) {
					t.Fatal(report)
				}
				got, ok, err := store.GetTournamentByID(rounderID)
				if err != nil || !ok || got.ResultSource != parsers.TournamentSourceHistory || got.FinishPos != 114 || got.BuyInCents != 220 || got.NetCents != -220 {
					t.Fatalf("tournament %+v, found %v, err %v", got, ok, err)
				}
			}
			feedImport(t, link, alerts, final)
			got, ok, err := store.GetTournamentByID(rounderID)
			if err != nil || !ok || got.ResultSource != parsers.TournamentSourceSummary || got.NetCents != 80 {
				t.Fatalf("updated summary %+v, found %v, err %v", got, ok, err)
			}
			rows, err := store.GetLedgerEntriesSince(time.Time{})
			if err != nil || len(rows) != 1 || rows[0].RunningTotalCents != 80 {
				t.Fatalf("ledger %+v, err %v", rows, err)
			}
		})
	}
}
