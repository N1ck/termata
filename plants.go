package main

import (
	"math"
	"math/rand/v2"
)

// drawKoru draws one unfurling fern frond: a spiral ribbon that thickens as it
// unrolls, a scalloped outer edge where the rolled pinnae sit, and a stem. Pale
// new growth at the tip of the coil, deepening to the stem. Each login varies the
// coil's tightness, turns and hand.
func drawKoru(r *rand.Rand) []string {
	const w, h = 40, 34
	p := newPixels(w, h)
	const (
		tip   = "#dcebb0" // new growth, nearly cream
		body  = "#8fc44f"
		outer = "#4f8a34"
		stem  = "#3d6b2a"
		edge  = "#a9d36a"
	)
	hand := 1.0
	if r.IntN(2) == 0 {
		hand = -1
	}
	turns := 1.9 + r.Float64()*0.4
	T := turns * 2 * math.Pi
	a := 12.0 / T // final radius about 12 px; turns sit about 6 px apart
	cx, cy := 20.0, 13.0
	phase := -T // so the coil ends at angle 0: the right-hand side (left if mirrored)
	pt := func(t float64) (float64, float64) {
		rr := a * t
		ang := t + phase
		return cx + hand*rr*math.Cos(ang), cy + rr*math.Sin(ang)
	}
	// the scalloped edge first, so the ribbon sits on top of it
	for t := T * 0.35; t <= T; t += 0.32 {
		x, y := pt(t)
		nx, ny := x-cx, y-cy
		n := math.Hypot(nx, ny)
		thick := 0.5 + 1.2*t/T
		p.disc(x+nx/n*(thick+0.4), y+ny/n*(thick+0.4), 0.8, edge)
	}
	for t := 0.0; t <= T; t += 0.02 {
		x, y := pt(t)
		f := t / T
		col := mix(tip, body, f*1.6)
		if f > 0.6 {
			col = mix(body, outer, (f-0.6)/0.4)
		}
		p.disc(x, y, 0.5+1.2*f, col)
	}
	// the stem: from the coil's end, a curve down and slightly back to the ground
	ex, ey := pt(T)
	c1x, c1y := ex+hand*2, ey+8
	bx, by := cx+hand*4, float64(h)
	for s := 0.0; s <= 1; s += 0.01 {
		u := 1 - s
		x := u*u*ex + 2*u*s*c1x + s*s*bx
		y := u*u*ey + 2*u*s*c1y + s*s*by
		p.disc(x, y, 1.7-0.3*s, mix(outer, stem, s))
	}
	return p.render()
}

// drawPohutukawa draws one flower head: a pompom of crimson stamens, each tipped
// with a gold anther, rising from a pale felted base, over a pair of leaves that
// are dark above and silver beneath. Each login regrows the stamens.
func drawPohutukawa(r *rand.Rand) []string {
	const w, h = 40, 30
	p := newPixels(w, h)
	const (
		leafTop  = "#2f5d3a"
		leafBack = "#9fae9a"
		rib      = "#6f8f6c"
		base     = "#b9c2ad"
		deep     = "#8e1528"
		bright   = "#e8394d"
		anther   = "#f2c94c"
	)
	cx, cy := 20.0, 17.0
	// leaves: two long ovals sweeping out and down
	leaf := func(dir float64) {
		for s := 0.0; s <= 1; s += 0.01 {
			x := cx + dir*(3+s*15)
			y := cy + 7 + s*5 - 4*math.Sin(s*math.Pi)*0.6
			half := 2.6 * math.Sin(s*math.Pi)
			p.disc(x, y-half*0.4, half*0.75, leafTop)
			p.disc(x, y+half*0.5, half*0.45, leafBack)
			p.set(int(x), int(y), rib)
		}
	}
	leaf(-1)
	leaf(1)
	// stamens: long filaments over a hemisphere, the backmost drawn first
	type stamen struct{ ang, length, bend float64 }
	var ss []stamen
	for i := 0; i < 90; i++ {
		ss = append(ss, stamen{
			ang:    math.Pi + r.Float64()*math.Pi + (r.Float64()-0.5)*0.5, // upward half, a little spill
			length: 7 + r.Float64()*6,
			bend:   (r.Float64() - 0.5) * 0.5,
		})
	}
	for _, s := range ss {
		var x, y float64
		for t := 0.0; t <= s.length; t += 0.25 {
			ang := s.ang + s.bend*t/s.length
			x = cx + math.Cos(ang)*t*1.2
			y = cy + math.Sin(ang)*t
			p.set(int(x), int(y), mix(deep, bright, t/s.length))
		}
		p.set(int(x), int(y), anther)
		if r.IntN(2) == 0 {
			p.set(int(x)+1, int(y), anther)
		}
	}
	p.disc(cx, cy+0.5, 2.1, base)
	return p.render()
}
