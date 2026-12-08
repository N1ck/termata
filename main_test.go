package main

import (
	"math/rand/v2"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestEaster(t *testing.T) {
	for y, want := range map[int]string{2024: "03-31", 2025: "04-20", 2026: "04-05", 2027: "03-28"} {
		if got := easter(y).Format("01-02"); got != want {
			t.Errorf("easter(%d) = %s, want %s", y, got, want)
		}
	}
}

// 2026 exercises Mondayisation: Anzac Day falls on a Saturday and Boxing Day on a
// Saturday, so both move to the Monday.
func TestHolidays2026(t *testing.T) {
	want := []string{"01-01", "01-02", "01-26", "02-06", "04-03", "04-06", "04-27",
		"06-01", "07-10", "10-26", "12-25", "12-28"}
	var got []string
	for k := range nzHolidays(2026) {
		got = append(got, k)
	}
	sort.Strings(got)
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("2026 holidays\n got %v\nwant %v", got, want)
	}
}

// 2027: New Year's Day is a Friday, Christmas a Saturday.
func TestHolidayPairs2027(t *testing.T) {
	h := nzHolidays(2027)
	for _, d := range []string{"01-01", "01-04", "12-27", "12-28"} {
		if _, ok := h[d]; !ok {
			t.Errorf("2027: missing holiday on %s", d)
		}
	}
}

func TestGulfMapIsRectangular(t *testing.T) {
	for i, row := range gulfMap {
		if len(row) != len(gulfMap[0]) {
			t.Fatalf("row %d is %d wide, want %d", i, len(row), len(gulfMap[0]))
		}
	}
}

func TestLoaderArt(t *testing.T) {
	src := "graphic = {\n\t\"  \\027[31m,  ,\",\n\t\" /\\\\ \",\n},\nother = {\n\t\"skip\",\n}"
	got := loaderArt(src)
	if len(got) != 2 {
		t.Fatalf("got %d lines, want 2: %q", len(got), got)
	}
	if !strings.Contains(got[0], "\033[31m") || !strings.Contains(got[1], `/\ `) {
		t.Errorf("escapes not converted: %q", got)
	}
}

func TestBarWidth(t *testing.T) {
	for _, f := range []float64{-1, 0, 0.33, 0.5, 1, 2} {
		if got := visible(bar(f, 16, "")); got != 16 {
			t.Errorf("bar(%g) is %d wide, want 16", f, got)
		}
	}
}

// Every piece draws something, no wider than an 84-column screen, whatever the dice.
func TestPiecesFit(t *testing.T) {
	for _, p := range pieces {
		if !p.ok() {
			continue
		}
		for seed := uint64(0); seed < 20; seed++ {
			lines := p.draw(rand.New(rand.NewPCG(seed, 1)))
			if len(lines) == 0 {
				t.Errorf("%s: drew nothing", p.name)
			}
			for _, l := range lines {
				if visible(l) > 84 {
					t.Errorf("%s: line %d wide: %q", p.name, visible(l), stripSGR(l))
					break
				}
			}
		}
	}
}

func TestPickByName(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 1))
	if got := pick("moon", r).name; got != "moon" {
		t.Errorf("pick(moon) = %s", got)
	}
}

// The sun is high at noon in an Auckland summer and below the horizon at midnight.
func TestSunAltitude(t *testing.T) {
	nz := time.FixedZone("NZDT", 13*3600)
	ra, dec := sunRADec(time.Date(2026, 12, 21, 13, 30, 0, 0, nz))
	if alt, _ := altAz(ra, dec, -36.85, 174.76, time.Date(2026, 12, 21, 13, 30, 0, 0, nz)); alt < 70 {
		t.Errorf("midsummer noon sun at %.1f deg, want above 70", alt)
	}
	ra, dec = sunRADec(time.Date(2026, 12, 21, 1, 0, 0, 0, nz))
	if alt, _ := altAz(ra, dec, -36.85, 174.76, time.Date(2026, 12, 21, 1, 0, 0, 0, nz)); alt > -10 {
		t.Errorf("midnight sun at %.1f deg, want below -10", alt)
	}
}

// Laid out with realistic facts, every piece fits a standard 80 x 24 terminal:
// 80 columns, and 22 rows so the blank lines and the prompt still fit.
func TestLayoutFits80x24(t *testing.T) {
	bar16 := bar(0.4, 16, "")
	in := info{
		host:  "larder",
		lines: []string{"os      FreeBSD 15.1-RELEASE-p8", "up      1 day 12 h", "load    1.47", "jails   29"},
		bars:  []string{"memory  " + bar16 + "  40%", "data    " + bar16 + "  38%", "system  " + bar16 + "  20%", "tank    " + bar16 + "  65%"},
	}
	for _, p := range pieces {
		if !p.ok() {
			continue
		}
		for seed := uint64(0); seed < 10; seed++ {
			out := layout(p.draw(rand.New(rand.NewPCG(seed, 2))), in, 200)
			if w := width(out); w > 80 {
				t.Errorf("%s: %d columns wide", p.name, w)
			}
			if len(out) > 22 {
				t.Errorf("%s: %d rows tall", p.name, len(out))
			}
		}
	}
}

// The loader sets a colour on one line and relies on it carrying into the next.
func TestLoaderArtCarriesColour(t *testing.T) {
	got := loaderArt("graphic = {\n\t\"\\027[31m,  ,\",\n\t\"/(  )\",\n},")
	if len(got) != 2 || !strings.Contains(got[1], "\033[31m/(") {
		t.Errorf("second line lost the red: %q", got)
	}
}

func TestLuaUnescape(t *testing.T) {
	for in, want := range map[string]string{`\027[31m`: "\033[31m", `a\\b`: `a\b`, `\\027`: `\027`} {
		if got := luaUnescape(in); got != want {
			t.Errorf("luaUnescape(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestObserverRejectsNonsense(t *testing.T) {
	t.Setenv("MASTHEAD_LATLON", "174.76,-36.85")
	if lat, _ := observer(); lat != -36.85 {
		t.Errorf("swapped lat/lon accepted: lat %v", lat)
	}
}
