package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand/v2"
	"strings"
)

//go:embed art/gecko.png
var geckoPNG []byte

// Unicode Braille numbers the left column 1, 2, 3, 7 and the right 4, 5, 6, 8.
var brailleBits = [4][2]rune{{1, 8}, {2, 16}, {4, 32}, {64, 128}}

const (
	geckoSkin  = 1
	barkShadow = 11
	barkGrain  = 12
	flankSpotA = 13
	flankSpotB = 14
)

func drawGecko(r *rand.Rand) []string {
	picture, err := png.Decode(bytes.NewReader(geckoPNG))
	if err != nil {
		panic(err)
	}
	sprite := picture.(*image.Paletted)
	var inks [256]string
	var texture [256]rune
	for i, swatch := range sprite.Palette {
		red, green, blue, _ := swatch.RGBA()
		inks[i] = sgr(fmt.Sprintf("\033[38;2;%d;%d;%dm", red>>8, green>>8, blue>>8))
		texture[i] = 0xff
		if noColour {
			switch light := color.GrayModel.Convert(swatch).(color.Gray).Y; {
			case light < 115:
				texture[i] = '⢑' - 0x2800
			case light < 200:
				texture[i] = '⣕' - 0x2800
			}
		}
	}
	var hidden [256]bool
	hidden[flankSpotA], hidden[flankSpotB] = r.IntN(2) == 0, r.IntN(2) == 0

	barkBackground := hexBG("#40332b")
	var lines []string
	for y := 0; y < sprite.Rect.Dy(); y += 4 {
		var line strings.Builder
		line.WriteString("  ")
		lastStyle := ""
		for x := 0; x < sprite.Rect.Dx(); x += 2 {
			var count [256]uint8
			var mask, bark, covered rune
			var ink, footInk uint8
			for dy, pair := range brailleBits {
				for dx, bit := range pair {
					c := sprite.ColorIndexAt(x+dx, y+dy)
					if c == 0 {
						continue
					}
					if hidden[c] {
						c = geckoSkin
					}
					covered |= bit
					mask |= bit & texture[c]
					count[c]++
					if count[c] > count[ink] {
						ink = c
					}
					if c == barkShadow || c == barkGrain {
						bark |= bit
					} else if count[c] > count[footInk] {
						footInk = c
					}
				}
			}

			style := inks[ink]
			if !noColour && bark != 0 && covered == 0xff {
				// Braille has one foreground colour per cell. The background carries the bark under a toe.
				if footInk != 0 {
					mask &^= bark
					style = inks[footInk]
				}
				style += barkBackground
			}
			glyph := rune(0x2800) + mask
			if covered == 0 {
				glyph, style = ' ', dim()
				if x%4 == 0 {
					glyph = '·'
				}
			}
			if lastStyle != style {
				line.WriteString(rst() + style)
				lastStyle = style
			}
			line.WriteRune(glyph)
		}
		lines = append(lines, line.String()+rst())
	}
	return lines
}
