// masthead prints one picture at login, picked at random, with the machine's facts
// beside it (or below, when the terminal is too narrow). It must be fast, read-only,
// need no root, and say nothing about a source that is missing: a Mac has no pools
// and no /boot/lua, and those lines and pieces simply drop out. Standard library only.
//
// A piece can be named as the argument (masthead koru) or in MASTHEAD_PIECE; with
// neither, one is picked at random. The names are in pieces.go.
// MASTHEAD_LATLON sets the observer for the sky, as "-36.85,174.76" (default Auckland).
// NO_COLOR turns colour off.
package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var noColour = os.Getenv("NO_COLOR") != ""

const reset = "\033[0m"

// sgr returns s unless colour is off.
func sgr(s string) string {
	if noColour {
		return ""
	}
	return s
}

func dim() string { return sgr("\033[90m") }
func rst() string { return sgr(reset) }

// hexFG is a truecolor foreground from "#rrggbb".
func hexFG(h string) string {
	r, g, b := rgb(h)
	return sgr(fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b))
}

func hexBG(h string) string {
	r, g, b := rgb(h)
	return sgr(fmt.Sprintf("\033[48;2;%d;%d;%dm", r, g, b))
}

func rgb(h string) (int, int, int) {
	x, _ := strconv.ParseUint(strings.TrimPrefix(h, "#"), 16, 32)
	return int(x >> 16), int(x >> 8 & 255), int(x & 255)
}

// deadline bounds every command masthead runs, together. A login must never wait
// on a hung pool: zpool can block in the kernel when a pool is suspended, and such a
// process cannot always be killed, so run gives up on it rather than waiting.
var deadline = time.Now().Add(800 * time.Millisecond)

func run(name string, args ...string) string {
	left := time.Until(deadline)
	if left <= 0 {
		return ""
	}
	done := make(chan string, 1)
	go func() {
		out, err := exec.Command(name, args...).Output()
		if err != nil {
			done <- ""
			return
		}
		done <- strings.TrimSpace(string(out))
	}()
	select {
	case s := <-done:
		return s
	case <-time.After(left):
		return ""
	}
}

func sysctl(key string) string { return run("sysctl", "-n", key) }

func sysctlInt(key string) float64 {
	f, _ := strconv.ParseFloat(sysctl(key), 64)
	return f
}

// visible is the width of s on screen, ignoring escape codes.
func visible(s string) int {
	n, esc := 0, false
	for _, r := range s {
		switch {
		case r == '\033':
			esc = true
		case esc:
			if r == 'm' {
				esc = false
			}
		default:
			n++
		}
	}
	return n
}

// termWidth asks the terminal for its width; 80 when it cannot tell.
func termWidth() int {
	var ws struct{ row, col, x, y uint16 }
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, os.Stdout.Fd(), uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&ws)))
	if e != 0 || ws.col == 0 {
		return 80
	}
	return int(ws.col)
}

// bar is a horizontal eighth-block bar on a dotted track.
func bar(frac float64, width int, ink string) string {
	frac = max(0, min(1, frac))
	eighths := int(frac*float64(width*8) + 0.5)
	full, part := eighths/8, eighths%8
	s := ink + strings.Repeat("█", full)
	used := full
	if part > 0 {
		s += string([]rune(" ▏▎▍▌▋▊▉")[part])
		used++
	}
	return s + dim() + strings.Repeat("·", width-used) + rst()
}

func uptime() string {
	f := strings.Fields(sysctl("kern.boottime")) // { sec = 1796630511, usec = ... }
	if len(f) < 4 {
		return ""
	}
	sec, err := strconv.ParseInt(strings.TrimSuffix(f[3], ","), 10, 64)
	if err != nil {
		return ""
	}
	d := time.Since(time.Unix(sec, 0))
	days, hours := int(d.Hours())/24, int(d.Hours())%24
	switch {
	case days > 1:
		return fmt.Sprintf("%d days %d h", days, hours)
	case days == 1:
		return fmt.Sprintf("1 day %d h", hours)
	}
	return fmt.Sprintf("%d h %d min", hours, int(d.Minutes())%60)
}

// info is the machine's facts: a title, labelled lines, and one bar per resource.
type info struct {
	host  string
	lines []string
	bars  []string
}

// facts gathers the info, with labels in the piece's ink.
func facts(ink string) info {
	host, _ := os.Hostname()
	host, _, _ = strings.Cut(host, ".")
	pools := strings.Split(run("zpool", "list", "-Hp", "-o", "name,size,alloc"), "\n")
	labW := 8 // labels line up, and a long pool name widens them all
	for _, l := range pools {
		if f := strings.Fields(l); len(f) == 3 {
			labW = max(labW, len(f[0])+1)
		}
	}
	lab := func(s string) string { return ink + fmt.Sprintf("%-*s", labW, s) + rst() }
	in := info{host: ink + sgr("\033[1m") + host + rst()}

	if runtime.GOOS == "darwin" {
		in.lines = append(in.lines, lab("os")+"macOS "+run("sw_vers", "-productVersion"))
	} else {
		in.lines = append(in.lines, lab("os")+run("uname", "-s")+" "+run("freebsd-version", "-u"))
	}
	if u := uptime(); u != "" {
		in.lines = append(in.lines, lab("up")+u)
	}
	if l := strings.Fields(strings.Trim(sysctl("vm.loadavg"), "{} ")); len(l) > 0 {
		in.lines = append(in.lines, lab("load")+l[0])
	}
	if j := run("jls", "name"); j != "" {
		in.lines = append(in.lines, lab("jails")+strconv.Itoa(len(strings.Fields(j))))
	}

	const w = 16
	// Memory held by programs: everything but free and inactive pages, less the ZFS
	// ARC, which ZFS gives back under pressure. Laundry (dirty pages waiting for swap)
	// is still held, so it counts as used. FreeBSD only.
	if runtime.GOOS == "freebsd" {
		page := sysctlInt("hw.pagesize")
		total := sysctlInt("vm.stats.vm.v_page_count") * page
		free := (sysctlInt("vm.stats.vm.v_free_count") + sysctlInt("vm.stats.vm.v_inactive_count")) * page
		arc := sysctlInt("kstat.zfs.misc.arcstats.size")
		if total > 0 {
			f := (total - free - arc) / total
			in.bars = append(in.bars, lab("memory")+bar(f, w, ink)+fmt.Sprintf(" %3.0f%%", 100*max(0, min(1, f))))
		}
	}
	// Every pool, smallest first.
	type pool struct {
		name        string
		size, alloc float64
	}
	var ps []pool
	for _, line := range pools {
		f := strings.Fields(line)
		if len(f) != 3 {
			continue
		}
		size, _ := strconv.ParseFloat(f[1], 64)
		alloc, _ := strconv.ParseFloat(f[2], 64)
		if size > 0 {
			ps = append(ps, pool{f[0], size, alloc})
		}
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].size < ps[j].size })
	for _, p := range ps {
		in.bars = append(in.bars, lab(p.name)+bar(p.alloc/p.size, w, ink)+fmt.Sprintf(" %3.0f%%", 100*p.alloc/p.size))
	}
	return in
}

// The layout is planned for a standard 80 x 24 terminal, whatever the window is,
// so the banner looks the same everywhere and never scrolls the prompt away.
const (
	stdCols = 80
	gap     = 4 // columns between the picture and the facts beside it
	ruleLen = 32
)

func width(lines []string) int {
	n := 0
	for _, l := range lines {
		n = max(n, visible(l))
	}
	return n
}

// column is the info stacked: title, rule, lines, a blank, bars.
func (in info) column() []string {
	out := append([]string{in.host, dim() + strings.Repeat("─", ruleLen) + rst()}, in.lines...)
	if len(in.bars) > 0 {
		out = append(append(out, ""), in.bars...)
	}
	return out
}

// strip is the info laid flat for under a wide picture: the title and a rule, then
// the lines and the bars side by side, so it takes five or six rows, not eleven.
func (in info) strip() []string {
	lw := width(in.lines)
	out := []string{in.host + " " + dim() + strings.Repeat("─", max(4, lw+gap+width(in.bars)-visible(in.host)-1)) + rst()}
	for i := 0; i < max(len(in.lines), len(in.bars)); i++ {
		l, b := "", ""
		if i < len(in.lines) {
			l = in.lines[i]
		}
		if i < len(in.bars) {
			b = in.bars[i]
		}
		out = append(out, l+strings.Repeat(" ", lw+gap-visible(l))+b)
	}
	return indent(out)
}

// layout puts the facts on the right of a narrow picture, centred on it, and under
// a wide one. cols is the real terminal width, used only when narrower than 80.
func layout(art []string, in info, cols int) []string {
	cols = min(cols, stdCols)
	col := in.column()
	aw := width(art)
	if aw > cols { // too narrow for the picture: facts only
		return indent(col)
	}
	if aw+gap+width(col) > cols {
		return append(append(append([]string{}, art...), ""), in.strip()...)
	}
	out := append([]string{}, art...)
	for len(out) < len(col) {
		out = append(out, "")
	}
	top := (len(out) - len(col)) / 2
	for i, l := range col {
		row := top + i
		out[row] += strings.Repeat(" ", aw+gap-visible(out[row])) + l
	}
	return out
}

func indent(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = "  " + l
	}
	return out
}

func main() {
	r := rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 0x6d617374))
	name := os.Getenv("MASTHEAD_PIECE")
	if len(os.Args) > 1 {
		name = os.Args[1] // masthead koru
	}
	p := pick(name, r)
	art := p.draw(r)
	fmt.Println()
	for _, l := range layout(art, facts(sgr(p.ink)), termWidth()) {
		fmt.Println(strings.TrimRight(l, " "))
	}
	fmt.Println()
	saveInk(p.ink)
}

// saveInk writes the picture's colour as SGR parameters (such as "31" or
// "38;2;127;178;74") to ~/.cache/masthead/ink, so the shell prompt can match the
// picture. A failure to write is ignored: the prompt keeps its default.
func saveInk(ink string) {
	dir := os.Getenv("XDG_CACHE_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return
		}
		dir = filepath.Join(home, ".cache")
	}
	dir = filepath.Join(dir, "masthead")
	if os.MkdirAll(dir, 0o755) != nil {
		return
	}
	code := strings.TrimSuffix(strings.TrimPrefix(ink, "\033["), "m")
	os.WriteFile(filepath.Join(dir, "ink"), []byte(code+"\n"), 0o644)
}
