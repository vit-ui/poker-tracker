package parsers

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/vit-ui/self-tracker/internal/money"
)

type TournamentFinish struct {
	Position       int
	ReEntries      int
	HandID         string
	EntryCents     *money.Cents
	TotalCostCents *money.Cents
	PayoutCents    *money.Cents
	At             time.Time
	eliminated     bool
	bareFinish     bool
	nonCash        bool
}

var (
	handFinish    = regexp.MustCompile(`^finished the tournament in ([0-9]+)(?:st|nd|rd|th) place\b(.*)$`)
	handPayout    = regexp.MustCompile(`^(?:(?:and )?received|wins the tournament and receives) \$([0-9][0-9,]*(?:\.[0-9]+)?)(?: USD)?\.?$`)
	handTotalCost = regexp.MustCompile(`^paid a total of \$([0-9][0-9,]*(?:\.[0-9]+)?)(?: USD)? (?:to enter|in entry fees)\.?$`)
	handEntry     = regexp.MustCompile(`^\$([0-9][0-9,]*(?:\.[0-9]+)?(?:\+\$?[0-9][0-9,]*(?:\.[0-9]+)?)*) USD\b`)
)

func (f *TournamentFinish) readLine(line string) {
	if strings.HasPrefix(line, "received ") || strings.HasPrefix(line, "finished the tournament") || strings.HasPrefix(line, "wins the tournament") {
		f.nonCash = f.nonCash || isNonCashPrize(line)
	}
	switch {
	case line == "finished the tournament":
		f.eliminated = true
	case strings.HasPrefix(line, "wins the tournament"):
		f.Position = 1
		line = strings.TrimSuffix(line, " - congratulations!")
	default:
		if match := handFinish.FindStringSubmatch(line); match != nil {
			f.eliminated = true
			f.Position, _ = strconv.Atoi(match[1])
			f.bareFinish = strings.TrimSpace(match[2]) == ""
			line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(match[2]), ","))
		}
	}
	if match := handPayout.FindStringSubmatch(line); match != nil {
		f.PayoutCents = tournamentAmount(match[1])
	}
	if match := handTotalCost.FindStringSubmatch(line); match != nil {
		f.TotalCostCents = tournamentAmount(match[1])
	}
}

func tournamentAmount(text string) *money.Cents {
	cents, err := money.Parse(strings.ReplaceAll(text, ",", ""))
	if err != nil {
		return nil
	}
	return &cents
}

func tournamentEntry(header string) *money.Cents {
	_, tournament, _ := strings.Cut(header, "Tournament #")
	_, description, _ := strings.Cut(tournament, ", ")
	match := handEntry.FindStringSubmatch(description)
	if match == nil {
		return nil
	}
	var totalCents money.Cents
	for _, component := range strings.Split(match[1], "+") {
		valueCents := tournamentAmount(strings.TrimPrefix(component, "$"))
		if valueCents == nil {
			return nil
		}
		var err error
		totalCents, err = money.Add(totalCents, *valueCents)
		if err != nil {
			return nil
		}
	}
	return &totalCents
}

type tournamentSequence struct {
	entryCents money.Cents
	nextStack  money.Cents
	reEntries  int
	review     bool
}

func (s *tournamentSequence) readHeader(header string, entryCents *money.Cents) {
	if s.review {
		return
	}
	if entryCents == nil || *entryCents <= 0 || s.entryCents != 0 && *entryCents != s.entryCents {
		s.review = true
		return
	}
	s.entryCents = *entryCents
	lower := strings.ToLower(header)
	const powerPathEntry = "$1.40+$0.10 USD"
	s.review = !(strings.Contains(lower, "hold'em") || strings.Contains(lower, "omaha")) || strings.Contains(lower, "match round") ||
		strings.Contains(lower, "power path") || strings.Contains(lower, "spin") || strings.Contains(lower, "free") || isNonCashPrize(header) ||
		strings.Contains(header, powerPathEntry)
}

func (s *tournamentSequence) observe(stack, delta money.Cents, complete bool, prior, current TournamentFinish) error {
	if current.HandID == "" || current.At.IsZero() {
		s.review = true
	}
	if prior.eliminated && current.HandID != prior.HandID {
		s.reEntries++
	} else if s.nextStack != 0 && stack != s.nextStack {
		s.review = true
	}
	if stack <= 0 || !complete || current.nonCash {
		s.review = true
	}
	var err error
	s.nextStack, err = money.Add(stack, delta)
	if s.nextStack < 0 || current.eliminated != (s.nextStack == 0) {
		s.review = true
	}
	return err
}

func (s tournamentSequence) resolve(f *TournamentFinish, spin bool) error {
	if s.review || spin || f.nonCash || s.entryCents == 0 {
		return nil
	}
	if f.PayoutCents == nil && f.bareFinish && f.Position > 1 {
		f.PayoutCents = new(money.Cents)
	}
	if f.TotalCostCents == nil && f.PayoutCents != nil {
		costCents, err := money.Multiply(s.entryCents, int64(f.ReEntries)+1)
		if err != nil {
			return err
		}
		f.TotalCostCents = &costCents
	}
	return nil
}
