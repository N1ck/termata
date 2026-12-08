package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
)

// Places named under the map when they fall inside the window shown, and, for
// land, only when the map actually draws land there: the coarse source data lacks
// several small islands. Approximate centres, to within a kilometre or two.
var gulfPlaces = []struct {
	name     string
	lat, lon float64
}{
	{"Auckland", -36.85, 174.76},
	{"Waitematā Harbour", -36.83, 174.70},
	{"Manukau Harbour", -37.00, 174.68},
	{"Firth of Thames", -37.05, 175.35},
	{"Rangitoto", -36.79, 174.86},
	{"Motutapu", -36.77, 174.91},
	{"Motuihe", -36.81, 174.94},
	{"Rakino", -36.73, 174.95},
	{"Waiheke", -36.80, 175.08},
	{"Ponui", -36.87, 175.18},
	{"Tiritiri Matangi", -36.60, 174.89},
	{"Whangaparāoa", -36.62, 174.78},
	{"Kawau", -36.42, 174.83},
	{"Hauturu", -36.20, 175.08},
	{"Aotea", -36.20, 175.42},
	{"Coromandel", -36.76, 175.50},
}

// drawGulf shows a different window onto the real Hauraki Gulf and Auckland's
// harbours at each login:
// land in green, the shoreline in sand, the sea as a faint grid.
func drawGulf(r *rand.Rand) []string {
	const w, h = 36, 12
	rows, cols := len(gulfMap), len(gulfMap[0])
	land := func(x, y int) bool {
		return y >= 0 && y < rows && x >= 0 && x < cols && gulfMap[y][x] == '#'
	}
	// try windows until one holds a fair mix of land and sea; else keep the closest
	var x0, y0 int
	bestX, bestY, bestOff := 0, 0, 2.0
	for try := 0; try < 200; try++ {
		x0, y0 = r.IntN(cols-w), r.IntN(rows-h)
		n := 0
		for y := y0; y < y0+h; y++ {
			for x := x0; x < x0+w; x++ {
				if land(x, y) {
					n++
				}
			}
		}
		f := float64(n) / (w * h)
		if f > 0.15 && f < 0.55 {
			bestX, bestY = x0, y0
			break
		}
		if off := math.Abs(f - 0.35); off < bestOff {
			bestX, bestY, bestOff = x0, y0, off
		}
	}
	x0, y0 = bestX, bestY
	d := newDots(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			mx, my := x0+x, y0+y
			switch {
			case !land(mx, my):
				d.set(x, y, 1)
			case !land(mx-1, my) || !land(mx+1, my) || !land(mx, my-1) || !land(mx, my+1):
				d.set(x, y, 3)
			default:
				d.set(x, y, 2)
			}
		}
	}
	out := d.render("\033[38;2;79;138;52m", "\033[38;2;194;163;122m")

	west := gulfW0 + float64(x0)*gulfDLon
	north := gulfN0 - float64(y0)*gulfDLat
	east, south := west+w*gulfDLon, north-h*gulfDLat
	var names []string
	for _, p := range gulfPlaces {
		if p.lon < west || p.lon > east || p.lat > north || p.lat < south {
			continue
		}
		water := strings.Contains(p.name, "Harbour") || strings.HasPrefix(p.name, "Firth")
		mx := int((p.lon - gulfW0) / gulfDLon)
		my := int((gulfN0 - p.lat) / gulfDLat)
		if water || land(mx, my) {
			names = append(names, p.name)
		}
	}
	km := math.Round(w * gulfDLon * 111.32 * math.Cos(rad(36.6)))
	line := fmt.Sprintf("%.0f km across", km)
	if len(names) > 0 {
		line = strings.Join(names, " · ") + " · " + line
	}
	out = append(out, "  "+dim()+line+rst())
	return out
}
