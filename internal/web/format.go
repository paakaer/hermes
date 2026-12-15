package web

import (
	"fmt"
	"strings"
	"time"
)

func firstName(name string) string {
	if f := strings.Fields(name); len(f) > 0 {
		return f[0]
	}
	return name
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// timeAgo says how long ago t was, in Italian: "adesso", "5 minuti fa",
// "un'ora fa", "ieri", "3 giorni fa".
func timeAgo(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "adesso"
	case d < time.Hour:
		return plural(int(d/time.Minute), "un minuto", "minuti") + " fa"
	case d < 24*time.Hour:
		return plural(int(d/time.Hour), "un'ora", "ore") + " fa"
	case d < 48*time.Hour:
		return "ieri"
	default:
		return fmt.Sprintf("%d giorni fa", int(d/(24*time.Hour)))
	}
}

// summary is the headline and the line under it for a list that has out
// finished and low running low.
func summary(out, low int) (headline, detail string) {
	var parts []string
	if out > 0 {
		parts = append(parts, plural(out, "1 finita", "finite"))
	}
	if low > 0 {
		parts = append(parts, plural(low, "1 sta finendo", "stanno finendo"))
	}
	switch n := out + low; n {
	case 0:
		return "Non manca niente.", "Quando qualcosa sta finendo, scrivilo qui sotto."
	case 1:
		return "Manca 1 cosa.", strings.Join(parts, " · ")
	default:
		return fmt.Sprintf("Mancano %d cose.", n), strings.Join(parts, " · ")
	}
}

var (
	weekdays = [...]string{"domenica", "lunedì", "martedì", "mercoledì", "giovedì", "venerdì", "sabato"}
	months   = [...]string{"gennaio", "febbraio", "marzo", "aprile", "maggio", "giugno", "luglio", "agosto", "settembre", "ottobre", "novembre", "dicembre"}
)

// dayLabel names the calendar day of t as seen from now (both in the same
// timezone): "Oggi, martedì 15 dicembre", "Ieri, lunedì 14 dicembre",
// "Sabato 12 dicembre". Other years get the year too.
func dayLabel(t, now time.Time) string {
	day := fmt.Sprintf("%s %d %s", weekdays[t.Weekday()], t.Day(), months[t.Month()-1])
	if t.Year() != now.Year() {
		day += fmt.Sprintf(" %d", t.Year())
	}
	// Whole calendar days apart, immune to daylight saving changes.
	midnight := func(x time.Time) time.Time { return time.Date(x.Year(), x.Month(), x.Day(), 0, 0, 0, 0, time.UTC) }
	switch int(midnight(now).Sub(midnight(t)) / (24 * time.Hour)) {
	case 0:
		return "Oggi, " + day
	case 1:
		return "Ieri, " + day
	}
	return strings.ToUpper(day[:1]) + day[1:]
}
