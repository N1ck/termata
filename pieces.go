package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"time"
)

// A piece is one picture. ink is a raw SGR colour, used for the facts' labels too,
// so the text matches the picture. ok reports whether this machine can draw it.
type piece struct {
	name string
	ink  string
	ok   func() bool
	draw func(r *rand.Rand) []string
}

func always() bool { return true }

func tc(h string) string { // raw truecolor SGR; sgr() decides whether it is printed
	r, g, b := rgb(h)
	return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
}

var pieces = []piece{
	{"beastie", "\033[31m", hasFile(beastiePath), drawBeastie},
	{"orb", "\033[31m", hasFile(orbPath), drawOrb},
	{"koru", tc("#7fb24a"), always, drawKoru},
	{"pohutukawa", tc("#d62839"), always, drawPohutukawa},
	{"sky", tc("#a8c5da"), always, drawSky},
	{"moon", tc("#d8d4c8"), always, drawMoon},
	{"year", tc("#d62839"), always, drawYear},
	{"gulf", tc("#81bb8b"), always, drawGulf},
	{"gecko", tc("#5fb83a"), always, drawGecko},
}

// pick returns the named piece if this machine can draw it, else a random one that it can.
func pick(name string, r *rand.Rand) piece {
	var ok []piece
	for _, p := range pieces {
		if !p.ok() {
			continue
		}
		if p.name == name {
			return p
		}
		ok = append(ok, p)
	}
	return ok[r.IntN(len(ok))]
}

// ---- dot canvas: one cell is a dot two columns wide --------------------------

// cell values: 0 blank, 1 dim dot, 2 ink dot, 3 accent dot
type dots struct {
	w, h int
	c    [][]int
}

func newDots(w, h int) *dots {
	d := &dots{w: w, h: h, c: make([][]int, h)}
	for y := range d.c {
		d.c[y] = make([]int, w)
	}
	return d
}

func (d *dots) set(x, y, v int) {
	if x >= 0 && y >= 0 && x < d.w && y < d.h {
		d.c[y][x] = v
	}
}

func (d *dots) render(ink, accent string) []string {
	var out []string
	for _, row := range d.c {
		var b strings.Builder
		b.WriteString("  ")
		for _, v := range row {
			switch v {
			case 1:
				b.WriteString(dim() + "· " + rst())
			case 2:
				b.WriteString(sgr(ink) + "● " + rst())
			case 3:
				b.WriteString(sgr(accent) + "● " + rst())
			default:
				b.WriteString("  ")
			}
		}
		out = append(out, strings.TrimRight(b.String(), " "))
	}
	return out
}

// ---- pixel canvas: half blocks, two square pixels per character, any colour ---

type pixels struct {
	w, h int
	c    [][]string // "#rrggbb" or "" for empty
}

func newPixels(w, h int) *pixels {
	p := &pixels{w: w, h: h, c: make([][]string, h)}
	for y := range p.c {
		p.c[y] = make([]string, w)
	}
	return p
}

func (p *pixels) set(x, y int, col string) {
	if x >= 0 && y >= 0 && x < p.w && y < p.h {
		p.c[y][x] = col
	}
}

// disc paints a filled circle of radius r at (x, y).
func (p *pixels) disc(x, y, r float64, col string) {
	for yy := int(y - r - 1); yy <= int(y+r+1); yy++ {
		for xx := int(x - r - 1); xx <= int(x+r+1); xx++ {
			dx, dy := float64(xx)+0.5-x, float64(yy)+0.5-y
			if dx*dx+dy*dy <= r*r {
				p.set(xx, yy, col)
			}
		}
	}
}

func (p *pixels) render() []string {
	var out []string
	for y := 0; y < p.h; y += 2 {
		var b strings.Builder
		b.WriteString("  ")
		for x := 0; x < p.w; x++ {
			top, bot := p.c[y][x], ""
			if y+1 < p.h {
				bot = p.c[y+1][x]
			}
			switch {
			case top == "" && bot == "":
				b.WriteString(" ")
			case noColour && top != "" && bot != "":
				b.WriteString("█")
			case top != "" && bot != "":
				b.WriteString(hexFG(top) + hexBG(bot) + "▀" + rst())
			case top != "":
				b.WriteString(hexFG(top) + "▀" + rst())
			default:
				b.WriteString(hexFG(bot) + "▄" + rst())
			}
		}
		out = append(out, strings.TrimRight(b.String(), " "))
	}
	// drop empty rows above and below the drawing
	for len(out) > 0 && strings.TrimSpace(out[0]) == "" {
		out = out[1:]
	}
	for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
		out = out[:len(out)-1]
	}
	return out
}

// mix blends two "#rrggbb" colours, t=0 gives a, t=1 gives b.
func mix(a, b string, t float64) string {
	t = max(0, min(1, t))
	ar, ag, ab := rgb(a)
	br, bg, bb := rgb(b)
	l := func(x, y int) int { return int(float64(x) + (float64(y-x))*t + 0.5) }
	return fmt.Sprintf("#%02x%02x%02x", l(ar, br), l(ag, bg), l(ab, bb))
}

// ---- FreeBSD's own art, read from the boot loader at run time ----------------

// The boot loader's logos (BSD-2-Clause, in the base system). Read, never copied,
// so they appear only where FreeBSD is installed.
const (
	beastiePath = "/boot/lua/gfx-beastie.lua"
	orbPath     = "/boot/lua/gfx-orb.lua"
)

func hasFile(path string) func() bool {
	return func() bool { _, err := os.Stat(path); return err == nil }
}

// loaderArt pulls the quoted lines out of a gfx-*.lua table and decodes the Lua
// escapes. The first table in the file is the colour one, which is the one wanted.
// The loader sets a colour on one line and relies on it carrying into the next, so
// each line here starts with the colour the last one ended in.
func loaderArt(src string) []string {
	var out []string
	started := false
	carry := ""
	for _, l := range strings.Split(src, "\n") {
		t := strings.TrimSpace(l)
		if !strings.HasPrefix(t, `"`) || !strings.HasSuffix(t, `",`) {
			if started && t == "}," {
				break
			}
			continue
		}
		started = true
		t = luaUnescape(t[1 : len(t)-2])
		line := carry + t
		carry = lastSGR(carry, t)
		if noColour {
			line = stripSGR(line)
		}
		out = append(out, "  "+line+rst())
	}
	return out
}

// luaUnescape decodes \\ and \ddd (decimal) in one left-to-right pass.
func luaUnescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		switch c := s[i+1]; {
		case c == '\\':
			b.WriteByte('\\')
			i++
		case c >= '0' && c <= '9':
			n, j := 0, i+1
			for ; j < len(s) && j < i+4 && s[j] >= '0' && s[j] <= '9'; j++ {
				n = n*10 + int(s[j]-'0')
			}
			b.WriteByte(byte(n))
			i = j - 1
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// lastSGR returns the colour in force after s, starting from prev. A reset clears it.
func lastSGR(prev, s string) string {
	cur := prev
	for i := 0; i < len(s); i++ {
		if s[i] != '\033' {
			continue
		}
		j := strings.IndexByte(s[i:], 'm')
		if j < 0 {
			break
		}
		seq := s[i : i+j+1]
		if seq == "\033[m" || seq == "\033[0m" {
			cur = ""
		} else {
			cur = seq
		}
		i += j
	}
	return cur
}

func stripSGR(s string) string {
	var b strings.Builder
	esc := false
	for _, r := range s {
		switch {
		case r == '\033':
			esc = true
		case esc:
			if r == 'm' {
				esc = false
			}
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func readArt(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return loaderArt(string(b))
}

func drawBeastie(*rand.Rand) []string { return readArt(beastiePath) }

// The orb file holds an ASCII image and a framebuffer one; loaderArt takes the first.
func drawOrb(*rand.Rand) []string { return readArt(orbPath) }

// clock is the time the pieces draw for. Tests set it to fix the sky and the year.
var clock = time.Now
