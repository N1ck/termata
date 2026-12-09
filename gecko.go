package main

import (
	"math"
	"math/rand/v2"
)

// drawGecko draws a Northland green gecko (Naultinus grayii) side on, gripping a
// mānuka twig with its prehensile tail wrapped round it. Vivid green above, paler
// beneath, with pale blotches along the flank, each edged gold or dark green. A
// male carries a blue band low on his side. Each login changes the blotches, the
// sex, the tail's grip and which way it faces.
//
// Markings from the Phil Bendle Collection (CitSciHub) and Wikipedia's Northland
// green gecko page. The mouth is left shut: its colour is uncited there.
func drawGecko(r *rand.Rand) []string {
	const w, h = 40, 30
	p := newPixels(w, h)
	const (
		green  = "#5fb83a"
		dark   = "#3a7f27"
		shade  = "#2c5e1f"
		belly  = "#b5d97a"
		blue   = "#4a86d0"
		eye    = "#d4a72c"
		pupil  = "#141410"
		bark   = "#6b4a33"
		barkHi = "#8d6a4a"
		leafC  = "#557a3e"
	)
	twigY := func(x float64) float64 { return 24 + (x-20)*0.05 }

	// spine from hip (t=0) to neck (t=1), with the body's half-depth
	spine := func(t float64) (x, y, rad float64) {
		x = 11 + t*15
		y = 16.5 - 1.0*math.Sin(t*math.Pi) - t*1.2
		rad = 2.2 + 1.1*math.Sin(t*math.Pi*0.9)
		return
	}

	// tail: from the hip down to the twig, then wound round it
	hx, hy, _ := spine(0)
	cx, cy := 5.0, twigY(5)
	coil := 3.0 + r.Float64()*0.5
	turn := 1.1 + r.Float64()*0.5
	start := -math.Pi/2 + 0.5 // top of the twig, a little forward
	sx, sy := cx+coil*math.Cos(start), cy+coil*math.Sin(start)
	type dab struct {
		x, y, rr float64
		col      string
	}
	var back, front []dab
	for s := 0.0; s <= 1; s += 0.02 {
		u := 1 - s
		x := u*u*hx + 2*u*s*(hx-4) + s*s*sx
		y := u*u*hy + 2*u*s*(hy-0.5) + s*s*sy
		front = append(front, dab{x, y, 1.9 - 0.7*s, mix(green, dark, s*0.6)})
	}
	for a := 0.0; a <= turn*2*math.Pi; a += 0.05 {
		ang := start - a // over the far side and under
		rad := coil - a*0.1
		x, y := cx+rad*math.Cos(ang), cy+rad*math.Sin(ang)
		d := dab{x, y, max(0.5, 1.2-a*0.07), dark}
		if math.Sin(ang) < -0.2 || math.Cos(ang) > 0 { // top and near side
			front = append(front, d)
		} else {
			d.col = shade
			back = append(back, d)
		}
	}
	for _, d := range back {
		p.disc(d.x, d.y, d.rr, d.col)
	}

	// the twig, lit along its upper edge, with a leafy side shoot
	for x := 0.0; x < w; x += 0.5 {
		p.disc(x, twigY(x), 1.5, bark)
	}
	for x := 0; x < w; x++ {
		p.set(x, int(twigY(float64(x))-1.2), barkHi)
	}
	for s := 0.0; s <= 1; s += 0.05 {
		p.disc(31+s*4, twigY(31)+s*3, 0.6, bark)
	}
	leaf := func(x, y, dx, dy float64) {
		for s := 0.0; s <= 1; s += 0.1 {
			p.disc(x+dx*s, y+dy*s, 1.1*math.Sin(s*math.Pi)+0.2, leafC)
		}
	}
	leaf(35, twigY(35)+3, 3, 1.5)
	leaf(33.5, twigY(33)+2, -1, 3.5)

	for _, d := range front {
		p.disc(d.x, d.y, d.rr, d.col)
	}

	// a leg: shoulder out to a raised elbow, then down to splayed toes on the twig
	limb := func(x0, y0, dir float64, col string) {
		ex, ey := x0+dir*2, y0+2.5
		fx := x0 + dir*3
		fy := twigY(fx) - 1.8
		for s := 0.0; s <= 1; s += 0.1 {
			p.disc(x0+(ex-x0)*s, y0+(ey-y0)*s, 1.0, col)
			p.disc(ex+(fx-ex)*s, ey+(fy-ey)*s, 0.7, col)
		}
		p.set(int(fx-1), int(fy+0.5), col)
		p.set(int(fx), int(fy+0.5), col)
		p.set(int(fx+1), int(fy+0.5), col)
	}
	limb(14, 17.5, 1, dark) // far legs, behind the body
	limb(24, 15.5, 1, dark)

	// body: green over a pale belly
	for t := 0.0; t <= 1; t += 0.02 {
		x, y, rad := spine(t)
		p.disc(x, y, rad, green)
	}
	for t := 0.1; t <= 0.95; t += 0.02 {
		x, y, rad := spine(t)
		p.set(int(x), int(y+rad-0.4), belly)
		p.set(int(x), int(y+rad-1.4), belly)
	}
	if r.IntN(2) == 0 { // male: a blue band low on the side
		for t := 0.12; t <= 0.9; t += 0.02 {
			x, y, rad := spine(t)
			p.set(int(x), int(y+rad-2.4), blue)
		}
	}

	// blotches in a row along the upper flank
	pale := []string{"#f4f1e2", "#ece59a", "#cdd3c8"}[r.IntN(3)]
	rim := []string{"#d9a830", shade}[r.IntN(2)]
	n := 3 + r.IntN(3)
	for i := 0; i < n; i++ {
		t := 0.12 + (float64(i)+0.2+r.Float64()*0.5)/float64(n)*0.8
		x, y, rad := spine(t)
		y -= rad * 0.4
		big := r.IntN(3) == 0
		k := b2i(big)
		for dy := 0; dy <= 1; dy++ {
			p.set(int(x)-1, int(y)+dy, rim)
			p.set(int(x)+1+k, int(y)+dy, rim)
			for dx := 0; dx <= k; dx++ {
				p.set(int(x)+dx, int(y)+dy, pale)
			}
		}
	}

	// head: a neck, a broad skull and a tapering snout, then the eye
	nx, ny, _ := spine(1)
	p.disc(nx+1, ny+0.2, 2.2, green)
	p.disc(nx+3.2, ny-0.4, 2.7, green)
	for s := 0.0; s <= 1; s += 0.1 {
		p.disc(nx+4+s*3.5, ny+s*0.8, 2.2-s*1.1, green)
	}
	for x := int(nx + 2); x <= int(nx+6); x++ { // throat and jaw
		p.set(x, int(ny+2), belly)
	}
	ex, ey := int(nx+4), int(ny-1.5) // eye: gold, 2 x 2, a slit pupil
	p.set(ex, ey, eye)
	p.set(ex+1, ey, eye)
	p.set(ex, ey+1, eye)
	p.set(ex+1, ey+1, pupil)
	p.set(int(nx+7), int(ny+0.3), shade) // nostril

	limb(13, 18, -1, green) // near legs in front
	limb(23, 16, -1, green)

	if r.IntN(2) == 0 { // face the other way
		for _, row := range p.c {
			for i, j := 0, len(row)-1; i < j; i, j = i+1, j-1 {
				row[i], row[j] = row[j], row[i]
			}
		}
	}
	return p.render()
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
