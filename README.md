# termata

termata prints a rotation of Waitematā / OS themed banners & sysinfo when you log in. Based on archey / bsdinfo, it works best on FreeBSD right now as it prints zfs info, can adapt it to work better on MacOS & Linux in future.

![Koru (fern) prompt with sysinfo](images/koru.svg)

There are nine pictures:

- `koru` and `pohutukawa`, regrown at each login
- `sky`, the stars over you right now
- `moon`, tonight's phase and the next full or new moon
- `year`, a dot for each day, with Auckland's public holidays
- `gulf`, a different part of the Hauraki Gulf each time
- `gecko`, a close-up of a Northland green gecko (*Naultinus grayii*), with a
  white lip stripe and a fresh pattern of pale spots at each login
- `beastie` and `orb`, FreeBSD's own logos, read from the boot loader

The stats are the OS, uptime, load, jail count, memory used and how full each ZFS
pool is. ZFS cache is not counted as used memory.

![koru](images/koru.svg)
![pōhutukawa](images/pohutukawa.svg)
![the sky over Auckland on a winter night](images/sky.svg)
![moon](images/moon.svg)
![the year so far](images/year.svg)
![Hauraki Gulf](images/gulf.svg)
![A right-facing Northland green gecko with a copper eye and white markings, gripping a branch](images/gecko.svg)
![FreeBSD orb](images/orb.svg)

The pictures above are drawn in the posterpole colour scheme at 80 columns,
with made-up stats.

## Install

```sh
go install github.com/jtrotsky/termata@latest
```

Add it to `~/.profile` (or `~/.zprofile` on a Mac):

```sh
command -v termata >/dev/null && termata
```

It needs Go 1.27 or later and nothing outside the standard library. It runs on
FreeBSD and macOS, needs no root and takes 10 to 20 ms. On a Mac the FreeBSD
logos and pool bars are left out. The koru and pōhutukawa need a terminal with
truecolor. The gecko uses Unicode Braille characters for its dots.

termata saves the picture's colour to `~/.cache/termata/ink`, so the prompt can
match it. For `/bin/sh`, in `~/.shrc`:

```sh
_prompt() {
	_e=$(printf '\033'); _ink=33
	[ -r ~/.cache/termata/ink ] && read -r _ink < ~/.cache/termata/ink
	PS1="\[${_e}[${_ink}m\]\h\[${_e}[0m\] \w \[${_e}[${_ink}m\]›\[${_e}[0m\] "
}
_prompt
termata() { command termata "$@"; _prompt; }
```

The `termata` function recolours the prompt when you run it by hand.

## Settings

| Variable | Effect |
|---|---|
| `TERMATA_PIECE` | Always show one picture, by name. `termata koru` does the same once. |
| `TERMATA_LATLON` | Where you are, for the sky and moon, e.g. `-36.85,174.76` (Auckland, the default) |
| `NO_COLOR` | No colour |

## Data

- Stars: the Yale Bright Star Catalogue, 5th revised edition, magnitude 4.5 or
  brighter (904 stars). `tools/stars.py` builds `stars_data.go`.
- Coast: Natural Earth 10m land and minor islands (public domain), at about 1 km
  per dot. `tools/gulf.py` builds `gulf_data.go`.
- Gecko: each pixel in `art/gecko.png` is one terminal dot. Palette entries 13
  and 14 mark where spots can grow. They share their colours with the plain
  greens, so preserve their indices when editing the image. The colours follow
  the [Northland green gecko species account](https://www.reptiles.org.nz/herpetofauna/native/naultinus-grayii).
- Holidays: the Holidays Act 2003, with Matariki dates from the schedule of Te
  Kāhui o Matariki Public Holiday Act 2022 (2026 to 2030).
- Moon: worked out from the average lunar month, to within about half a day.

Redraw the pictures with `TERMATA_SHOTS=images go test -run TestShots`.
