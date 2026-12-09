package main

import (
	"bytes"
	"image"
	"image/png"
	"math/rand/v2"
	"testing"
)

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
