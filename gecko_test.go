package main

import (
	"bytes"
	"image"
	"image/png"
	"math/rand/v2"
	"testing"
)

func TestGeckoFitsLoginBanner(t *testing.T) {
	art := drawGecko(rand.New(rand.NewPCG(15, 3)))
	if w, h := width(art), len(art); w != 42 || h != 9 {
		t.Fatalf("gecko is %d columns by %d rows, want 42 by 9", w, h)
	}
}

func TestGeckoFlankPatterns(t *testing.T) {
	picture, err := png.Decode(bytes.NewReader(geckoPNG))
	if err != nil {
		t.Fatal(err)
	}
	base := picture.(*image.Paletted)
	pattern := func(seed uint64) string {
		sprite := *base
		sprite.Pix = bytes.Clone(base.Pix)
		paintGeckoMarkings(&sprite, rand.New(rand.NewPCG(seed, 3)))
		white := make([]byte, len(sprite.Pix))
		for i, c := range sprite.Pix {
			switch base.Pix[i] {
			case flankGreen, flankShade:
				if c == geckoWhite {
					white[i] = 1
				}
			default:
				if c != base.Pix[i] {
					t.Fatalf("seed %d changed a dot outside the flank at pixel %d", seed, i)
				}
			}
		}
		return string(white)
	}

	if pattern(15) != pattern(15) {
		t.Fatal("the README seed produced different markings on the second draw")
	}
	seen := map[string]bool{}
	for seed := range 16 {
		seen[pattern(uint64(seed))] = true
	}
	if len(seen) != 16 {
		t.Fatalf("got %d distinct arrangements of white markings for 16 seeds", len(seen))
	}
}

func TestGeckoShowsBarkBetweenToes(t *testing.T) {
	saved := noColour
	noColour = false
	defer func() { noColour = saved }()

	picture, err := png.Decode(bytes.NewReader(geckoPNG))
	if err != nil {
		t.Fatal(err)
	}
	sprite := picture.(*image.Paletted)
	rows := parse(drawGecko(rand.New(rand.NewPCG(15, 3))))
	shared := 0
	for y := 0; y < sprite.Rect.Dy(); y += 4 {
		for x := 0; x < sprite.Rect.Dx(); x += 2 {
			var bark, toe rune
			for dy, pair := range brailleBits {
				for dx, bit := range pair {
					switch sprite.ColorIndexAt(x+dx, y+dy) {
					case 0:
					case barkShadow, barkGrain:
						bark |= bit
					default:
						toe |= bit
					}
				}
			}
			if toe == 0 || bark == 0 {
				continue
			}
			shared++
			cell := rows[y/4][2+x/2]
			dots := cell.ch - 0x2800
			if cell.bg != "" || dots != toe|bark {
				t.Fatalf("at (%d,%d), want all toe and bark dots on the terminal background, got %+v", x, y, cell)
			}
		}
	}
	if shared == 0 {
		t.Fatal("no cells with toes over exposed bark")
	}
}
