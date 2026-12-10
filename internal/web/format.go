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
