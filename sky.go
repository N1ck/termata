package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type star struct {
	ra, dec, mag float64 // degrees, J2000; visual magnitude
	name         string  // Bayer designation, bright stars only
}

// Common names for the brightest stars, and the Māori names of four of them.
var starNames = map[string]string{
	"Alp CMa": "Sirius (Takurua)", "Alp Car": "Canopus (Atutahi)", "Alp Cen": "Rigil Kentaurus",
	"Alp Boo": "Arcturus", "Alp Lyr": "Vega", "Alp Aur": "Capella", "Bet Ori": "Rigel (Puanga)",
	"Alp CMi": "Procyon", "Alp Eri": "Achernar", "Alp Ori": "Betelgeuse", "Bet Cen": "Hadar",
	"Alp Aql": "Altair", "Alp Cru": "Acrux", "Alp Tau": "Aldebaran", "Alp Sco": "Antares (Rēhua)",
	"Alp Vir": "Spica", "Bet Gem": "Pollux", "Alp PsA": "Fomalhaut", "Alp Cyg": "Deneb",
	"Bet Cru": "Mimosa", "Alp Leo": "Regulus", "Eps CMa": "Adhara", "Alp Gem": "Castor",
	"Gam Cru": "Gacrux", "Lam Sco": "Shaula", "Gam Ori": "Bellatrix", "Bet Tau": "Elnath",
	"Bet Car": "Miaplacidus", "Eps Ori": "Alnilam", "Alp Gru": "Alnair", "Zet Ori": "Alnitak",
	"Alp Pav": "Peacock", "Alp Per": "Mirfak",
}

// The Pleiades, Matariki, marked when they are up.
const matarikiRA, matarikiDec = 56.75, 24.12

func observer() (lat, lon float64) {
	lat, lon = -36.85, 174.76 // Auckland
	if v := os.Getenv("MASTHEAD_LATLON"); v != "" {
		a, b, ok := strings.Cut(v, ",")
		la, e1 := strconv.ParseFloat(strings.TrimSpace(a), 64)
		lo, e2 := strconv.ParseFloat(strings.TrimSpace(b), 64)
		if ok && e1 == nil && e2 == nil {
			lat, lon = la, lo
		}
	}
	return
}

func rad(d float64) float64 { return d * math.Pi / 180 }
func deg(r float64) float64 { return r * 180 / math.Pi }

// daysJ2000 is days since 2000-01-01 12:00 UTC.
func daysJ2000(t time.Time) float64 {
	return t.UTC().Sub(time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)).Hours() / 24
}

// altAz converts J2000 equatorial coordinates to altitude and azimuth (from north,
// eastward) for an observer. Precession since 2000 (about 0.3 deg) is ignored.
func altAz(ra, dec, lat, lon float64, t time.Time) (alt, az float64) {
	gmst := math.Mod(280.46061837+360.98564736629*daysJ2000(t), 360)
	ha := rad(gmst + lon - ra)
	d, l := rad(dec), rad(lat)
	sinAlt := math.Sin(d)*math.Sin(l) + math.Cos(d)*math.Cos(l)*math.Cos(ha)
	alt = math.Asin(sinAlt)
	az = math.Atan2(-math.Cos(d)*math.Sin(ha), math.Sin(d)*math.Cos(l)-math.Cos(d)*math.Sin(l)*math.Cos(ha))
	return deg(alt), math.Mod(deg(az)+360, 360)
}

// sunRADec is the low-precision solar position (Astronomical Almanac, good to ~0.01 deg).
func sunRADec(t time.Time) (ra, dec float64) {
	n := daysJ2000(t)
	L := rad(math.Mod(280.460+0.9856474*n, 360))
	g := rad(math.Mod(357.528+0.9856003*n, 360))
	lam := L + rad(1.915)*math.Sin(g) + rad(0.020)*math.Sin(2*g)
	eps := rad(23.439 - 0.0000004*n)
	ra = deg(math.Atan2(math.Cos(eps)*math.Sin(lam), math.Cos(lam)))
	dec = deg(math.Asin(math.Sin(eps) * math.Sin(lam)))
	return math.Mod(ra+360, 360), dec
}

// drawSky draws the real sky over the observer right now, as a 180-degree
// panorama from the horizon to 66 degrees up, facing a random compass point.
func drawSky(r *rand.Rand) []string {
	const w, h = 39, 11 // 180/38 deg per column, 6 deg per row, up to 66
	now := time.Now()
	lat, lon := observer()
	faces := []struct {
		name string
		az   float64
	}{{"north", 0}, {"east", 90}, {"south", 180}, {"west", 270}}
	face := faces[r.IntN(len(faces))]
	left := face.az - 90

	d := newDots(w, h)
	best := make([][]float64, h)
	for i := range best {
		best[i] = make([]float64, w)
		for j := range best[i] {
			best[i][j] = 99
		}
	}
	place := func(alt, az float64) (int, int, bool) {
		off := math.Mod(az-left+720, 360)
		if alt < 0 || alt >= 6*h || off > 180 {
			return 0, 0, false
		}
		return int(math.Round(off / 180 * (w - 1))), h - 1 - int(alt/6), true
	}
	type seen struct {
		name string
		mag  float64
	}
	var named []seen
	for _, s := range brightStars {
		alt, az := altAz(s.ra, s.dec, lat, lon, now)
		x, y, ok := place(alt, az)
		if !ok || s.mag >= best[y][x] {
			continue
		}
		best[y][x] = s.mag
		switch {
		case s.mag < 1:
			d.set(x, y, 3)
		case s.mag < 2.5:
			d.set(x, y, 2)
		case s.mag < 4:
			d.set(x, y, 1)
		}
		if n, ok := starNames[s.name]; ok && alt > 4 {
			named = append(named, seen{n, s.mag})
		}
	}
	matariki := false
	if alt, az := altAz(matarikiRA, matarikiDec, lat, lon, now); alt > 0 {
		if x, y, ok := place(alt, az); ok {
			d.set(x, y, 3)
			matariki = true
		}
	}
	out := d.render("\033[38;2;168;197;218m", "\033[1;97m")

	// the compass along the horizon
	axis := []rune(strings.Repeat(" ", 2*w+2))
	for _, c := range []struct {
		l  string
		az float64
	}{{"N", 0}, {"NE", 45}, {"E", 90}, {"SE", 135}, {"S", 180}, {"SW", 225}, {"W", 270}, {"NW", 315}} {
		off := math.Mod(c.az-left+720, 360)
		if off > 180 {
			continue
		}
		col := 2 + 2*int(math.Round(off/180*(w-1)))
		for i, ch := range c.l {
			if col+i < len(axis) {
				axis[col+i] = ch
			}
		}
	}
	out = append(out, dim()+strings.TrimRight(string(axis), " ")+rst())

	sort.Slice(named, func(i, j int) bool { return named[i].mag < named[j].mag })
	var names []string
	for i := 0; i < len(named) && len(names) < 3; i++ {
		if len(names) > 0 && named[i].name == names[len(names)-1] {
			continue
		}
		names = append(names, named[i].name)
	}
	if matariki {
		names = append(names, "Matariki")
	}
	cap := fmt.Sprintf("  %sthe sky over you at %s, facing %s", dim(), now.Format("15:04"), face.name)
	if sra, sdec := sunRADec(now); true {
		if sa, _ := altAz(sra, sdec, lat, lon, now); sa > -6 {
			cap += " · the sun is up, so these are hidden"
		}
	}
	out = append(out, cap+rst())
	if len(names) > 0 {
		out = append(out, "  "+dim()+"brightest: "+strings.Join(names, ", ")+rst())
	}
	return out
}
