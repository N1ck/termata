package main

import (
	"image"
	"math/rand/v2"
)

// # is the pale centre of a marking and + is its rim.
var geckoBlotches = [][]string{
	{
		".........++++...",
		".++++...++##++..",
		"+####++++#####++",
		"+##############+",
		".++##########++.",
		"...++++####++...",
		"......++###+....",
		"........+++.....",
	},
	{
		"...++++....",
		".++####++..",
		"+########+.",
		"+#########+",
		".+#######+.",
		"..++###++..",
		"...+###+...",
		"....+++....",
	},
	{
		".++++.........",
		"+####++..++++.",
		"+######++####+",
		"+############+",
		".++#########+.",
		"...++++.++##+.",
		"..........++..",
	},
	{
		"...++..",
		".++##+.",
		"+#####+",
		"+#####+",
		".+###+.",
		"..+++..",
	},
}

var geckoFlecks = [][]string{
	{"##.", "###", ".#."},
	{".##.", "####", ".###"},
	{".##", "###", "##.", ".#."},
}

func paintGeckoMarkings(sprite *image.Paletted, r *rand.Rand) {
	var back []image.Point
	for x := 0; x < sprite.Rect.Dx(); x++ {
		for y := 0; y < sprite.Rect.Dy(); y++ {
			c := sprite.ColorIndexAt(x, y)
			if c == flankGreen || c == flankShade {
				back = append(back, image.Pt(x, y))
				break
			}
		}
	}

	rim := []uint8{geckoGold, geckoDarkGreen}[r.IntN(2)]
	for _, band := range []struct {
		count, depth int
		rim          uint8
		shapes       [][]string
	}{
		{3 + r.IntN(3), 4, rim, geckoBlotches},
		{4 + r.IntN(3), 13, 0, geckoBlotches},
		{3 + r.IntN(4), 20, 0, geckoFlecks},
	} {
		count := min(band.count, len(back))
		for i := 0; i < count; i++ {
			start, end := i*len(back)/count, (i+1)*len(back)/count
			margin := (end - start) / 5
			centre := back[start+margin+r.IntN(end-start-2*margin)]
			centre.Y += band.depth + r.IntN(5) - 2
			shape := band.shapes[r.IntN(len(band.shapes))]
			paintGeckoSpot(sprite, centre, shape, band.rim, r.IntN(2) == 0)
		}
	}
}

func paintGeckoSpot(sprite *image.Paletted, centre image.Point, shape []string, rim uint8, flip bool) {
	for dy, row := range shape {
		for dx, mark := range row {
			x := centre.X + dx - len(row)/2
			if flip {
				x = centre.X + (len(row)-1)/2 - dx
			}
			y := centre.Y + dy - len(shape)/2
			c := sprite.ColorIndexAt(x, y)
			if c != flankGreen && c != flankShade {
				continue
			}
			switch mark {
			case '#':
				sprite.SetColorIndex(x, y, geckoWhite)
			case '+':
				if rim != 0 {
					sprite.SetColorIndex(x, y, rim)
				}
			}
		}
	}
}
