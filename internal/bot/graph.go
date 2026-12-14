package bot

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"sort"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/vit-ui/self-tracker/internal/money"
)

type point struct {
	date       time.Time
	valueCents money.Cents
}

func graphPNG(points []point) ([]byte, error) {
	canvas := image.NewRGBA(image.Rect(0, 0, 1100, 540))
	paint := func(x, y, w, h int, c color.RGBA) {
		draw.Draw(canvas, image.Rect(x, y, x+w, y+h), image.NewUniform(c), image.Point{}, draw.Src)
	}
	paint(0, 0, 1100, 540, color.RGBA{17, 27, 45, 255})
	ink := color.RGBA{225, 234, 249, 255}
	digits := map[rune]string{'0': "75557", '1': "26227", '2': "71747", '3': "71717", '4': "55711", '5': "74717", '6': "74757", '7': "71111", '8': "75757", '9': "75717", '-': "00700", '.': "00002", '$': "36763", ':': "02020"}
	label := func(x, y int, text string) {
		for _, r := range text {
			for j, v := range digits[r] {
				for k := 0; k < 3; k++ {
					if (v-'0')&(4>>k) != 0 {
						paint(x+k*3, y+j*3, 3, 3, ink)
					}
				}
			}
			x += 12
		}
	}
	low, high := points[0].valueCents, points[0].valueCents
	for _, p := range points {
		low = min(low, p.valueCents)
		high = max(high, p.valueCents)
	}
	if low == high {
		if low > 0 {
			low--
		} else {
			high++
		}
	}
	from, to := points[0].date, points[len(points)-1].date
	for i := 0; i <= 4; i++ {
		y := 40 + 105*i
		paint(300, y, 760, 1, color.RGBA{57, 74, 99, 255})
		v := money.Cents(float64(high) + (float64(low)-float64(high))*float64(i)/4)
		label(14, y-7, "$"+v.String())
	}
	label(300, 488, from.Format("2006-01-02 15:04"))
	label(860, 488, to.Format("2006-01-02 15:04"))
	line := color.RGBA{66, 220, 188, 255}
	lastX, lastY := 0, 0
	for i, p := range points {
		x := 300 + 760*i/max(len(points)-1, 1)
		if to.After(from) {
			x = 300 + int(760*float64(p.date.Sub(from))/float64(to.Sub(from)))
		}
		y := 40 + int(420*(float64(high)-float64(p.valueCents))/(float64(high)-float64(low)))
		if i > 0 {
			n := max(1, x-lastX, y-lastY, lastY-y)
			for j := 0; j <= n; j++ {
				paint(lastX+(x-lastX)*j/n, lastY+(y-lastY)*j/n, 4, 4, line)
			}
		}
		lastX, lastY = x, y
	}
	var buf bytes.Buffer
	err := png.Encode(&buf, canvas)
	return buf.Bytes(), err
}

func (b *Bot) graph(chat int64, games []game, w window, balance bool) {
	var points []point
	var valueCents money.Cents
	var err error
	title := "Cumulative game results · USD"
	if balance {
		title = "Bankroll · USD · all activity in period"
		entries, e := b.store.GetLedgerEntriesSince(time.Time{})
		if e != nil {
			send(b.tg, chat, "Cannot read balance history.")
			return
		}
		sort.SliceStable(entries, func(i, j int) bool { return entries[i].Date.Before(entries[j].Date) })
		for _, entry := range entries {
			if !w.to.IsZero() && !entry.Date.Before(w.to) {
				break
			}
			if w.contains(entry.Date) && len(points) == 0 {
				points = append(points, point{entry.Date, valueCents})
			}
			valueCents, err = money.Add(valueCents, entry.AmountCents)
			if err != nil {
				break
			}
			if w.contains(entry.Date) {
				points = append(points, point{entry.Date, valueCents})
			}
		}
	} else {
		for i := len(games) - 1; i >= 0; i-- {
			if len(points) == 0 {
				points = append(points, point{games[i].date, 0})
			}
			valueCents, err = money.Add(valueCents, games[i].netCents)
			if err != nil {
				break
			}
			points = append(points, point{games[i].date, valueCents})
		}
	}
	if err != nil || len(points) == 0 {
		send(b.tg, chat, "No plottable results for this selection.")
		return
	}
	data, err := graphPNG(points)
	if err == nil {
		photo := tgbotapi.NewPhoto(chat, tgbotapi.FileBytes{Name: "history.png", Bytes: data})
		photo.Caption = fmt.Sprintf("%s\n%s to %s · %s → %s", title, points[0].date.Format(time.DateOnly), points[len(points)-1].date.Format(time.DateOnly), FormatSignedUSD(points[0].valueCents), FormatSignedUSD(valueCents))
		_, err = b.tg.Send(photo)
	}
	if err != nil {
		send(b.tg, chat, "Could not send the graph. Try again.")
	}
}
