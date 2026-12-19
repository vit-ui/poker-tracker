package parsers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vit-ui/self-tracker/internal/money"
)

func TestTournamentFinishEvidence(t *testing.T) {
	const first = "PokerStars Hand #9900000101: Tournament #9900000111, $0.98+$0.12 USD Hold'em No Limit - Level I (10/20) - 2025/02/10 22:00:00 ET\nDealt to AnonHero01 [As Ad]\n"
	const next = "PokerStars Hand #9900000102: Tournament #9900000111, $0.98+$0.12 USD Hold'em No Limit - Level I (10/20) - 2025/02/10 22:01:00 ET\n"
	const finish = "AnonHero01 finished the tournament in 5th place and received $5.61\n"
	const summary = "*** SUMMARY ***\n"
	for _, test := range []struct {
		name, body   string
		position     int
		payout, cost money.Cents
	}{
		{"cash receipt and per-entry price", first + finish + summary, 5, 561, -1},
		{"explicit grand total", first + finish + "AnonHero01 paid a total of $2.20 in entry fees\n" + summary, 5, 561, 220},
		{"missing cash evidence", first + "AnonHero01 finished the tournament in 5th place\n" + summary, 5, -1, -1},
		{"explicit zero receipt", first + "AnonHero01 finished the tournament in 5th place and received $0.00.\n" + summary, 5, 0, -1},
		{"ticket face value", first + "AnonHero01 finished the tournament in 5th place and received $5.61 Ticket\n" + summary, 5, -1, -1},
		{"other player's finish", first + "AnonOpponent02 finished the tournament in 5th place and received $5.61\n" + summary, 0, -1, -1},
		{"incomplete candidate", first + finish, 0, -1, -1},
		{"resumed play in unfinished hand", first + finish + summary + next + "Dealt to AnonHero01 [8s 9d]\n", 0, -1, -1},
		{"table activity after finish", first + finish + summary + next + summary, 5, 561, -1},
		{"winner paid", first + "AnonHero01 wins the tournament and receives $11.32 - congratulations!\n" + summary, 1, 1132, -1},
		{"winner ticket", first + "AnonHero01 wins the tournament and receives $1.00 Step 2 Ticket - congratulations!\n" + summary, 1, -1, -1},
		{"winner", first + "AnonHero01 wins the tournament - congratulations!\n" + summary, 1, -1, -1},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "tournament.txt")
			if err := os.WriteFile(path, []byte(test.body), 0600); err != nil {
				t.Fatal(err)
			}
			_, stats, err := ParseCashFile(path, "AnonHero01")
			if err != nil {
				t.Fatal(err)
			}
			if test.position == 0 {
				if stats.Finish != nil {
					t.Fatalf("unexpected finish %+v", stats.Finish)
				}
				return
			}
			finish := stats.Finish
			if finish == nil || finish.Position != test.position || finish.EntryCents == nil || *finish.EntryCents != 110 {
				t.Fatalf("finish = %+v", finish)
			}
			for _, check := range []struct {
				name string
				got  *money.Cents
				want money.Cents
			}{{"payout", finish.PayoutCents, test.payout}, {"entry total", finish.TotalCostCents, test.cost}} {
				if (check.got == nil) != (check.want == -1) || check.got != nil && *check.got != check.want {
					t.Errorf("%s = %v, want %v", check.name, check.got, check.want)
				}
			}
		})
	}
}

func TestObservedTournamentReentries(t *testing.T) {
	const header = "PokerStars Hand #%d: Tournament #9900000100, $0.98+$0.12 USD Hold'em No Limit - Level I (10/20) - 2025/02/10 22:00:00 ET\n"
	const dealt = "Dealt to AnonHero01 [As Ad]\n"
	const bust = "AnonHero01 finished the tournament\n"
	const summary = "*** SUMMARY ***\n"
	for _, test := range []struct {
		name  string
		hands []string
		want  int
	}{
		{"still playing", []string{dealt + summary}, 0},
		{"opponent leaves", []string{dealt + "AnonOpponent01 finished the tournament\n" + summary}, 0},
		{"partial", []string{dealt + bust}, 0},
		{"resumed after elimination", []string{dealt + bust + summary, summary, dealt + summary}, 1},
		{"two reentries", []string{dealt + bust + summary, dealt + "AnonHero01 finished the tournament in 90th place\n" + summary}, 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "hands.txt")
			var history string
			for i, hand := range test.hands {
				history += fmt.Sprintf(header, 9900000101+i) + hand
			}
			if err := os.WriteFile(path, []byte(history), 0600); err != nil {
				t.Fatal(err)
			}
			_, _, prior, err := ParseCashFileFrom(path, "AnonHero01", nil)
			if err != nil {
				t.Fatal(err)
			}
			history += fmt.Sprintf(header, 9900000101+len(test.hands)) + dealt + "AnonHero01 finished the tournament in 8th place\n" + summary
			if err := os.WriteFile(path, []byte(history), 0600); err != nil {
				t.Fatal(err)
			}
			for _, state := range []*ParseState{nil, prior} {
				_, stats, _, err := ParseCashFileFrom(path, "AnonHero01", state)
				if err != nil {
					t.Fatal(err)
				}
				if stats.Finish == nil || stats.Finish.ReEntries != test.want || stats.Finish.Position != 8 {
					t.Fatalf("finish %+v, want %d reentries", stats.Finish, test.want)
				}
			}
		})
	}
}

func TestMTTAmountsFromContinuousHands(t *testing.T) {
	const first = "PokerStars Hand #9900000301: Tournament #9900000300, $0.90+$0.10 USD Hold'em No Limit - Level I (10/20) - 2025/02/10 22:00:00 ET\nTable '9900000300 1' 8-max Seat #2 is the button\nSeat 1: AnonHero01 (1500 in chips)\nAnonHero01: posts the ante 3\nAnonHero01: posts big blind 20\nDealt to AnonHero01 [As Ad]\n"
	const folded = "AnonHero01: folds\n*** SUMMARY ***\n"
	const busted = "AnonHero01: raises 1477 to 1497 and is all-in\nAnonHero01 finished the tournament\n*** SUMMARY ***\n"
	const final = "PokerStars Hand #9900000302: Tournament #9900000300, $0.90+$0.10 USD Hold'em No Limit - Level II (15/30) - 2025/02/10 22:01:00 ET\nTable '9900000300 2' 8-max Seat #3 is the button\nSeat 1: AnonHero01 (1477 in chips)\nDealt to AnonHero01 [Ah Ks]\nAnonHero01: calls 1477 and is all-in\nAnonHero01 finished the tournament in 19th place"
	const summary = "\n*** SUMMARY ***\n"
	const loss = first + folded + final + summary
	const paid = " and received $2.75."
	for _, tc := range []struct {
		name, history         string
		costCents, prizeCents money.Cents
	}{
		{"one entry", loss, 100, 0},
		{"cash prize", first + folded + final + paid + summary, 100, 275},
		{"reentry", first + busted + strings.ReplaceAll(final, "1477", "1500") + paid + summary, 200, 275},
		{"gap", first + folded + strings.ReplaceAll(final, "1477", "1250") + paid + summary, -1, 275},
		{"spin", strings.ReplaceAll(loss, "8-max", "3-max"), -1, -1},
		{"no price", strings.ReplaceAll(loss, "$0.90+$0.10 USD", "Freeroll"), -1, -1},
		{"satellite", strings.ReplaceAll(loss, "Hold'em", "Satellite Hold'em"), -1, -1},
		{"ticket", first + folded + final + " and received $11.00 Ticket" + summary, -1, -1},
		{"shootout", strings.ReplaceAll(loss, "Level", "Match Round I, Level"), -1, -1},
		{"ambiguous satellite entry", strings.ReplaceAll(loss, "$0.90+$0.10", "$1.40+$0.10"), -1, -1},
		{"price changed", strings.Replace(loss, "$0.90+$0.10", "$1.80+$0.20", 1), -1, -1},
		{"missing summary", strings.Replace(loss, "*** SUMMARY ***", "", 1), -1, -1},
		{"not all in", strings.Replace(loss, "calls 1477", "calls 100", 1), -1, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "mtt.txt")
			if err := os.WriteFile(path, []byte(tc.history), 0600); err != nil {
				t.Fatal(err)
			}
			_, stats, err := ParseCashFile(path, "AnonHero01")
			if err != nil {
				t.Fatal(err)
			}
			f := stats.Finish
			if f == nil {
				t.Fatal("missing finish")
			}
			for _, v := range []struct {
				name string
				got  *money.Cents
				want money.Cents
			}{
				{"cost", f.TotalCostCents, tc.costCents}, {"prize", f.PayoutCents, tc.prizeCents},
			} {
				if (v.got == nil) != (v.want < 0) || v.got != nil && *v.got != v.want {
					t.Errorf("%s = %v, want %v", v.name, v.got, v.want)
				}
			}
		})
	}
}
