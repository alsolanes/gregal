package web

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// A reviewer can conflate two visits with the same day and month in
// different years. Anchor an observed weekday to its actual civil date.
// No current-clock assumptions, time zones, code execution or network.
var calendarDay = regexp.MustCompile(`(?i)\b(?:monday|tuesday|wednesday|thursday|friday|saturday|sunday|dilluns|dimarts|dimecres|dijous|divendres|dissabte|diumenge|lunes|martes|mi[eé]rcoles|jueves|viernes|s[aá]bado|domingo)\b`)
var calendarDate = regexp.MustCompile(`(?i)\b(?:([12]\d{3})-(\d{2})-(\d{2})|(\d{1,2}) (?:de |d['’])?(\pL+) (?:del? )?([12]\d{3})|(\pL+) (\d{1,2}),? ([12]\d{3})|(\d{1,2})/(\d{1,2})/([12]\d{3}))\b`)

var monthIndex = func() map[string]int {
	out := map[string]int{}
	for _, names := range []string{
		"gener febrer març abril maig juny juliol agost setembre octubre novembre desembre",
		"january february march april may june july august september october november december",
		"enero febrero marzo abril mayo junio julio agosto septiembre octubre noviembre diciembre",
	} {
		for i, name := range strings.Fields(names) {
			out[name] = i + 1
		}
	}
	return out
}()

func civilDate(m []string) (time.Time, bool) {
	number := func(i int) int { n, _ := strconv.Atoi(m[i]); return n }
	var y, mon, d int
	switch {
	case m[1] != "":
		y, mon, d = number(1), number(2), number(3)
	case m[4] != "":
		y, mon, d = number(6), monthIndex[strings.ToLower(m[5])], number(4)
	case m[7] != "":
		y, mon, d = number(9), monthIndex[strings.ToLower(m[7])], number(8)
	default:
		d, mon, y = number(10), number(11), number(12)
		if mon > 12 {
			d, mon = mon, d
		} else if d <= 12 && d != mon {
			return time.Time{}, false
		}
	}
	date := time.Date(y, time.Month(mon), d, 0, 0, 0, 0, time.UTC)
	return date, date.Year() == y && int(date.Month()) == mon && date.Day() == d
}

func calendarFacts(text string) []string {
	if !calendarDay.MatchString(text) {
		return nil
	}
	names := [...]string{"diumenge, domingo", "dilluns, lunes", "dimarts, martes", "dimecres, miércoles", "dijous, jueves", "divendres, viernes", "dissabte, sábado"}
	seen := map[time.Time]bool{}
	var dates []string
	for _, m := range calendarDate.FindAllStringSubmatch(text, 48) {
		date, ok := civilDate(m)
		if !ok || seen[date] {
			continue
		}
		seen[date] = true
		dates = append(dates, fmt.Sprintf("%s = %s (%s)", date.Format("2006-01-02"), date.Weekday(), names[date.Weekday()]))
		if len(dates) == 6 {
			break
		}
	}
	return dates
}
