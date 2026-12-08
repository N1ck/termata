package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"time"
)

// ---- the moon ----------------------------------------------------------------

const synodic = 29.530588 // days, new moon to new moon

// moonAge is days since the last new moon, from a reference new moon of
// 2000-01-06 18:14 UTC. Good to about half a day: phase, not eclipse prediction.
func moonAge(t time.Time) float64 {
	ref := time.Date(2000, 1, 6, 18, 14, 0, 0, time.UTC)
	return math.Mod(t.Sub(ref).Hours()/24, synodic)
}

func drawMoon(*rand.Rand) []string {
	now := time.Now()
	age := moonAge(now)
	p := age / synodic
	k := math.Cos(2 * math.Pi * p)
	lat, _ := observer()
	d := newDots(15, 13)
	cx, cy, rr := 7.0, 6.0, 6.2
	for y := 0; y < d.h; y++ {
		for x := 0; x < d.w; x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			dist := math.Hypot(dx, dy)
			if dist > rr {
				continue
			}
			hw := math.Sqrt(rr*rr - dy*dy)
			if lat < 0 {
				dx = -dx // from the south the moon is upside down: the lit side swaps
			}
			lit := (p < 0.5 && dx > hw*k) || (p >= 0.5 && dx < -hw*k)
			switch {
			case lit:
				d.set(x, y, 2)
			case dist > rr-1.1:
				d.set(x, y, 1) // the dark limb, so a new moon still shows
			}
		}
	}
	names := []string{"new moon", "waxing crescent", "first quarter", "waxing gibbous", "full moon", "waning gibbous", "last quarter", "waning crescent"}
	name := names[int(math.Floor(p*8+0.5))%8]
	// the next full or new moon after today; within a day of one, name the other
	untilFull := math.Mod(synodic/2-age+synodic, synodic)
	untilNew := synodic - age
	if untilFull < 1 {
		untilFull += synodic
	}
	if untilNew < 1 {
		untilNew += synodic
	}
	when := func(days float64) string {
		return now.Add(time.Duration(days * 24 * float64(time.Hour))).Format("Mon 2 Jan")
	}
	next := "full moon " + when(untilFull)
	if untilNew < untilFull {
		next = "new moon " + when(untilNew)
	}
	out := d.render("\033[38;2;216;212;200m", "")
	return append(out, "",
		"  "+sgr("\033[1m")+name+rst()+dim()+fmt.Sprintf(" · %.0f%% lit", (1-k)/2*100)+rst(),
		"  "+dim()+"next "+next+rst())
}

// ---- the year so far, with Auckland's public holidays ------------------------

func easter(y int) time.Time { // anonymous Gregorian algorithm
	a, b, c := y%19, y/100, y%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	n := h + l - 7*m + 114
	return time.Date(y, time.Month(n/31), n%31+1, 0, 0, 0, 0, time.Local)
}

// matariki is the Matariki public holiday, from the schedule of Te Kāhui o
// Matariki Public Holiday Act 2022. Years past the table show no Matariki.
var matariki = map[int]string{2026: "07-10", 2027: "06-25", 2028: "07-14", 2029: "07-06", 2030: "06-21"}

// nzHolidays returns Auckland's public holidays for year y, keyed "MM-DD", on the
// day they are observed (Holidays Act 2003 Mondayisation).
func nzHolidays(y int) map[string]string {
	day := func(m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.Local) }
	h := map[string]string{}
	add := func(t time.Time, name string) { h[t.Format("01-02")] = name }
	monday := func(t time.Time) time.Time { // a weekend holiday moves to Monday
		switch t.Weekday() {
		case time.Saturday:
			return t.AddDate(0, 0, 2)
		case time.Sunday:
			return t.AddDate(0, 0, 1)
		}
		return t
	}
	pair := func(a time.Time, an, bn string) { // two days running, both kept off the weekend
		switch a.Weekday() {
		case time.Friday:
			add(a, an)
			add(a.AddDate(0, 0, 3), bn)
		case time.Saturday:
			add(a.AddDate(0, 0, 2), an)
			add(a.AddDate(0, 0, 3), bn)
		case time.Sunday:
			add(a.AddDate(0, 0, 2), an)
			add(a.AddDate(0, 0, 1), bn)
		default:
			add(a, an)
			add(a.AddDate(0, 0, 1), bn)
		}
	}
	nthMonday := func(m time.Month, n int) time.Time {
		t := day(m, 1)
		for t.Weekday() != time.Monday {
			t = t.AddDate(0, 0, 1)
		}
		return t.AddDate(0, 0, 7*(n-1))
	}
	pair(day(time.January, 1), "New Year's Day", "Day after New Year's")
	anniv := day(time.January, 29) // Auckland Anniversary: the Monday nearest 29 January
	switch wd := anniv.Weekday(); {
	case wd >= time.Tuesday && wd <= time.Thursday:
		anniv = anniv.AddDate(0, 0, -int(wd-time.Monday))
	case wd >= time.Friday:
		anniv = anniv.AddDate(0, 0, 8-int(wd))
	case wd == time.Sunday:
		anniv = anniv.AddDate(0, 0, 1)
	}
	add(anniv, "Auckland Anniversary")
	add(monday(day(time.February, 6)), "Waitangi Day")
	e := easter(y)
	add(e.AddDate(0, 0, -2), "Good Friday")
	add(e.AddDate(0, 0, 1), "Easter Monday")
	add(monday(day(time.April, 25)), "Anzac Day")
	add(nthMonday(time.June, 1), "King's Birthday")
	if m, ok := matariki[y]; ok {
		h[m] = "Matariki"
	}
	add(nthMonday(time.October, 4), "Labour Day")
	pair(day(time.December, 25), "Christmas Day", "Boxing Day")
	return h
}

func drawYear(*rand.Rand) []string {
	now := time.Now()
	hol := nzHolidays(now.Year())
	past, gold := "\033[38;2;214;40;57m", "\033[38;2;242;201;76m"
	var out []string
	next := ""
	for m := time.January; m <= time.December; m++ {
		days := time.Date(now.Year(), m+1, 0, 0, 0, 0, 0, time.Local).Day()
		var b strings.Builder
		b.WriteString("  " + dim() + m.String()[:3] + rst() + " ")
		for dd := 1; dd <= days; dd++ {
			t := time.Date(now.Year(), m, dd, 0, 0, 0, 0, time.Local)
			name, isHol := hol[t.Format("01-02")]
			today := t.YearDay() == now.YearDay()
			if isHol && next == "" && !today && t.After(now) {
				next = name + ", " + t.Format("Mon 2 Jan")
			}
			switch {
			case today:
				b.WriteString(sgr("\033[1;97m") + "◉ " + rst())
			case isHol:
				b.WriteString(sgr(gold) + "● " + rst())
			case t.Before(now):
				b.WriteString(sgr(past) + "● " + rst())
			default:
				b.WriteString(dim() + "· " + rst())
			}
		}
		out = append(out, strings.TrimRight(b.String(), " "))
	}
	yearDays := time.Date(now.Year(), 12, 31, 0, 0, 0, 0, time.Local).YearDay()
	foot := fmt.Sprintf("  %sday %d of %d · gold: holidays", dim(), now.YearDay(), yearDays)
	if next != "" {
		foot += " · next: " + next
	}
	return append(out, "", foot+rst())
}
