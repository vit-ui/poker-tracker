package bot

import (
	"strings"
	"time"
)

type window struct {
	period   string
	from, to time.Time
}

func (w window) contains(t time.Time) bool {
	return !t.Before(w.from) && (w.to.IsZero() || t.Before(w.to))
}

func periodWindow(period string, now time.Time) (window, bool) {
	switch period {
	case "today", "week", "month", "all", "":
		return window{period, statsSince(period, now), time.Time{}}, true
	}
	dates := strings.Fields(period)
	if len(dates) != 2 {
		return window{}, false
	}
	a, e := time.Parse(time.DateOnly, dates[0])
	z, f := time.Parse(time.DateOnly, dates[1])
	return window{period, a, z.AddDate(0, 0, 1)}, e == nil && f == nil && !z.Before(a)
}

func (w window) previous() window {
	end := w.from
	start := end.AddDate(0, 0, -1)
	switch w.period {
	case "month":
		start = end.AddDate(0, -1, 0)
	case "week":
		start = end.AddDate(0, 0, -7)
	default:
		if !w.to.IsZero() {
			start = end.Add(-w.to.Sub(end))
		}
	}
	return window{"previous", start, end}
}
