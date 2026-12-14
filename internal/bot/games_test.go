package bot

import (
	"bytes"
	"image/png"
	"strings"
	"testing"
	"time"

	"github.com/vit-ui/self-tracker/internal/money"
	"github.com/vit-ui/self-tracker/internal/parsers"
	"github.com/vit-ui/self-tracker/internal/storage"
)

func TestGameSelection(t *testing.T) {
	store := newStatsStore(t)
	now := time.Date(2026, 12, 12, 14, 0, 0, 0, time.UTC)
	for _, item := range []struct {
		id, kind string
		days     int
		netCents money.Cents
	}{
		{"9001", "mtt", 1, 75}, {"9002", "spingo", 0, -100}, {"9003", "mtt", 9, 0}, {"9004", "mtt", 25, 15}} {
		_, err := store.AppendTournament(parsers.Tournament{Date: now.AddDate(0, 0, -item.days), Type: item.kind, TournamentID: item.id, BuyInCents: 100, FinishPos: 2, NetCents: item.netCents})
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := store.UpdateTournamentHandStats("9001", 25, 15, 30, 25, true); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateTournamentHandStats("9005", 10, 5, 4, 10, true); err != nil {
		t.Fatal(err)
	}
	if err := store.AppendCashSession(parsers.CashSession{Date: now.Add(-time.Hour), FirstHandID: "g1", Hands: 4, Stake: "NL5", NetCents: -50}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args       string
		stats      bool
		want, prev int
		first      money.Cents
	}{
		{"", false, 1, 0, -100}, {"3", false, 3, 0, -100}, {"mtt wins 10", false, 2, 0, 100}, {"today", false, 2, 0, -100}, {"id 9001", false, 1, 0, 100}, {"stake NL5", false, 1, 0, -50}, {"buyin 1 even", false, 1, 0, 0}, {"2026-12-03 2026-12-11", false, 2, 0, 100}, {"mtt last 1 compare", true, 1, 1, 100}, {"week compare", true, 3, 1, -100}, {"month", true, 4, 0, -100}, {"all", false, 5, 0, -100},
	} {
		t.Run(tc.args, func(t *testing.T) {
			f, ok := parseGames(tc.args, now, tc.stats)
			if !ok {
				t.Fatal(tc.args)
			}
			if tc.stats {
				saved, ok := parseGames(f.args(), now, true)
				if !ok || saved.args() != f.args() {
					t.Fatal("saved filter", f.args())
				}
			}
			games, previous, err := f.selectGames(store)
			if err != nil || len(games) != tc.want || len(previous) != tc.prev || games[0].netCents != tc.first {
				t.Fatalf("%v %v %v", games, previous, err)
			}
			if tc.args == "id 9001" {
				text := games[0].detail()
				for _, want := range []string{"KO", "Cash prize · $1.75", "Bounties · $0.25", "Total winnings · $2.00", "Net · +$1.00"} {
					if !strings.Contains(text, want) {
						t.Error(text)
					}
				}
			}
		})
	}
	for _, args := range []string{"0", "-1", "1 2", "cash spins", "mtt stake NL5", "cash buyin 1", "week month", "wins losses", "2026-01-10 2026-01-01", "id abc", "last", "today x", "compare"} {
		for _, stats := range []bool{true, false} {
			if _, ok := parseGames(args, now, stats); ok {
				t.Errorf("accepted %q", args)
			}
		}
	}
}

func TestStatusAndGraph(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	rows := []storage.LedgerEntry{
		{Type: "deposit", AmountCents: 10000, Date: now},
		{Type: "cash_session", AmountCents: -110, Date: now.Add(-24 * time.Hour)},
		{Type: "tournament", AmountCents: 20, Date: now.Add(-time.Hour)},
		{Type: "reward", AmountCents: 50, Date: now},
		{Type: "tournament", AmountCents: 120, Date: now.AddDate(0, 0, -15)},
	}
	for _, tc := range []struct {
		hours int
		want  money.Cents
	}{{12, 20}, {24, -90}, {168, -90}, {720, 30}} {
		got, err := resultsNet(rows, now.Add(-time.Duration(tc.hours)*time.Hour), now)
		if err != nil || got != tc.want {
			t.Fatal(tc, got, err)
		}
	}
	for _, values := range [][]point{{{now, 0}, {now, 0}}, {{now, -500}, {now.Add(time.Hour), 400}}} {
		data, err := graphPNG(values)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil || img.Bounds().Dx() != 1100 {
			t.Fatal(err)
		}
	}
}

func TestRegisteredHelpCoverage(t *testing.T) {
	for _, cmd := range commandList {
		text := helpText(cmd.name)
		if !strings.Contains(text, "/"+cmd.name) || strings.Contains(text, "\n"+"/lastsession") || strings.Contains(text, "\\n") || len([]rune(text)) > 4096 || cmd.name == "start" {
			t.Errorf("%s: %s", cmd.name, text)
		}
	}
	for _, name := range []string{"version", "limits", "status", "menu", "pending", "paths", "schedule", "notify", "config", "credentials", "alerts"} {
		if !strings.Contains(helpText(name), "takes no arguments") {
			t.Error(name)
		}
	}
}

func TestAverageCents(t *testing.T) {
	for _, tc := range []struct {
		total money.Cents
		n     int
		want  money.Cents
	}{{5, 2, 3}, {-5, 2, -3}, {4, 2, 2}, {0, 3, 0}} {
		if got := averageCents(tc.total, tc.n); got != tc.want {
			t.Errorf("average of %s over %d games = %s, want %s", tc.total, tc.n, got, tc.want)
		}
	}
}
