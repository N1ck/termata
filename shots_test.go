package main

// TestShots draws each piece to an SVG for the README, as it looks in a terminal
// with the posterpole colour scheme. It runs only when TERMATA_SHOTS names an
// output folder:
//
//	TERMATA_SHOTS=images go test -run TestShots
//
// The facts are made up and the clock is fixed, so the pictures do not change
// from run to run and say nothing about the machine that made them.

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// posterpole, the terminal theme the README pictures are drawn in.
var shotPalette = [16]string{
	"#2c2c30", "#a97070", "#778c73", "#cc9166", "#6c7f93", "#b894af", "#8ea4a2", "#afa79d",
	"#a5a59c", "#bc8f8f", "#92a38f", "#d9ac8c", "#8a99a8", "#ccb3c6", "#aabbba", "#c6c0b9",
}

const (
	shotBG, shotFG = "#1f1f1f", "#c6c0b9"
	cellW, cellH   = 9.0, 18.0
	pad            = 16.0
)

type cell struct {
	ch     rune
	fg, bg string
	bold   bool
}

// parse turns lines with SGR codes into rows of styled cells.
func parse(lines []string) [][]cell {
	var rows [][]cell
	for _, l := range lines {
		var row []cell
		fg, bg, bold := shotFG, "", false
		rs := []rune(l)
		for i := 0; i < len(rs); i++ {
			if rs[i] != '\033' || i+1 >= len(rs) || rs[i+1] != '[' {
				row = append(row, cell{rs[i], fg, bg, bold})
				continue
			}
			j := i + 2
			for j < len(rs) && rs[j] != 'm' {
				j++
			}
			codes := strings.Split(string(rs[i+2:j]), ";")
			for k := 0; k < len(codes); k++ {
				n, _ := strconv.Atoi(codes[k])
				switch {
				case n == 0:
					fg, bg, bold = shotFG, "", false
				case n == 1:
					bold = true
				case n >= 30 && n <= 37:
					fg = shotPalette[n-30]
				case n >= 90 && n <= 97:
					fg = shotPalette[n-90+8]
				case (n == 38 || n == 48) && k+4 < len(codes) && codes[k+1] == "2":
					r, _ := strconv.Atoi(codes[k+2])
					g, _ := strconv.Atoi(codes[k+3])
					b, _ := strconv.Atoi(codes[k+4])
					c := fmt.Sprintf("#%02x%02x%02x", r, g, b)
					if n == 38 {
						fg = c
					} else {
						bg = c
					}
					k += 4
				}
			}
			i = j
		}
		rows = append(rows, row)
	}
	return rows
}

func TestGeckoShowsBarkBetweenToes(t *testing.T) {
	saved := noColour
	noColour = false
	defer func() { noColour = saved }()

	for _, row := range parse(drawGecko(rand.New(rand.NewPCG(15, 3)))) {
		for _, c := range row {
			if c.bg == "#40332b" && c.ch > '⠀' && c.ch < '⣿' {
				return
			}
		}
	}
	t.Fatal("no partial toe dots over the bark background")
}

// svg draws the cells. Blocks, dots and rules become shapes, so the pictures do
// not depend on the reader's fonts; the rest is text.
func svg(rows [][]cell) string {
	cols := 80.0
	w, h := pad*2+cols*cellW, pad*2+float64(len(rows))*cellH
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">`+"\n", w, h, w, h)
	fmt.Fprintf(&b, `<rect width="100%%" height="100%%" rx="8" fill="%s"/>`+"\n", shotBG)
	fmt.Fprintf(&b, `<g font-family="'Fira Code', Menlo, Consolas, monospace" font-size="15">`+"\n")
	rect := func(x, y, rw, rh float64, col string) {
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`+"\n", x, y, rw+0.3, rh+0.3, col)
	}
	var brailleDefined [256]bool
	for r, row := range rows {
		y := pad + float64(r)*cellH
		for c, ce := range row {
			x := pad + float64(c)*cellW
			if ce.bg != "" {
				rect(x, y, cellW, cellH, ce.bg)
			}
			switch {
			case ce.ch == '█': // only bars use it, inset like the partial blocks
				rect(x, y+2, cellW, cellH-4, ce.fg)
			case ce.ch == '▀':
				rect(x, y, cellW, cellH/2, ce.fg)
			case ce.ch == '▄':
				rect(x, y+cellH/2, cellW, cellH/2, ce.fg)
			case ce.ch >= '▉' && ce.ch <= '▏':
				eighths := float64('▏'-ce.ch) + 1
				rect(x, y+2, cellW*eighths/8, cellH-4, ce.fg)
			case ce.ch == '●':
				fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s"/>`+"\n", x+cellW/2, y+cellH/2, ce.fg)
			case ce.ch == '·':
				fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="1.2" fill="%s"/>`+"\n", x+cellW/2, y+cellH/2, ce.fg)
			case ce.ch >= '⠁' && ce.ch <= '⣿':
				mask := ce.ch - 0x2800
				if !brailleDefined[mask] {
					fmt.Fprintf(&b, `<defs><g id="dots%d">`, mask)
					for dy, pair := range brailleBits {
						for dx, bit := range pair {
							if mask&bit != 0 {
								fmt.Fprintf(&b, `<circle cx="%.2f" cy="%.2f" r="1.45"/>`, (float64(dx)+0.5)*cellW/2, (float64(dy)+0.5)*cellH/4)
							}
						}
					}
					b.WriteString("</g></defs>\n")
					brailleDefined[mask] = true
				}
				fmt.Fprintf(&b, `<use href="#dots%d" x="%.1f" y="%.1f" fill="%s"/>`+"\n", mask, x, y, ce.fg)
			case ce.ch == '◉':
				fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="none" stroke="%s" stroke-width="1.4"/>`+"\n", x+cellW/2, y+cellH/2, ce.fg)
			case ce.ch == '─':
				rect(x, y+cellH/2-0.5, cellW, 1, ce.fg)
			case ce.ch == ' ':
			default:
				weight := ""
				if ce.bold {
					weight = ` font-weight="bold"`
				}
				s := string(ce.ch)
				switch s {
				case "&":
					s = "&amp;"
				case "<":
					s = "&lt;"
				case ">":
					s = "&gt;"
				}
				fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="%s"%s>%s</text>`+"\n", x, y+cellH*0.75, ce.fg, weight, s)
			}
		}
	}
	b.WriteString("</g>\n</svg>\n")
	return b.String()
}

func TestShots(t *testing.T) {
	dir := os.Getenv("TERMATA_SHOTS")
	if dir == "" {
		t.Skip("set TERMATA_SHOTS to an output folder to draw the README pictures")
	}
	// a clear winter night in Auckland
	clock = func() time.Time { return time.Date(2026, 6, 21, 21, 30, 0, 0, time.FixedZone("NZST", 12*3600)) }
	defer func() { clock = time.Now }()

	for i, p := range pieces {
		if !p.ok() {
			t.Logf("skip %s: not available here", p.name)
			continue
		}
		ink := p.ink
		lab := func(s string) string { return ink + fmt.Sprintf("%-8s", s) + reset }
		b := func(f float64) string { return bar(f, 16, ink) + fmt.Sprintf(" %3.0f%%", f*100) }
		in := info{
			host:  ink + "\033[1m" + "larder" + reset,
			lines: []string{lab("os") + "FreeBSD 15.1-RELEASE", lab("up") + "12 days 4 h", lab("load") + "0.42", lab("jails") + "6"},
			bars:  []string{lab("memory") + b(0.41), lab("tank") + b(0.65), lab("zroot") + b(0.20)},
		}
		art := p.draw(rand.New(rand.NewPCG(uint64(i)+7, 3)))
		out := append([]string{""}, layout(art, in, 80)...)
		path := filepath.Join(dir, p.name+".svg")
		if err := os.WriteFile(path, []byte(svg(parse(out))), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
