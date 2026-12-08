# masthead

masthead prints one picture when you log in, with the machine's facts beside it.
The picture changes at every login. Several are live: the sky overhead right now,
tonight's moon, and the year so far.

```
                 ,        ,
                /(        )`
                \ \___   / |
                /- _  `-/  '
               (/\/ \ \   /\            larder
               / /   | `    \           ────────────────────────────────
               O O   ) /    |           os      FreeBSD 15.1-RELEASE
               `-^--'`<     '           up      12 days 4 h
              (_.)  _  )   /            load    0.42
               `.___/`    /             jails   6
                 `-----' /
    <----.     __ / __   \              memory  ██████▌·········  40%
    <----|====O)))==) \) /====|         tank    ██████████▍·····  65%
    <----'    `--' `.__,' \
                 |        |
                  \       /       /\
             ______( (_  / \______/
           ,'  ,-----'   |
           `--{__________)
```

## The pictures

| Piece | What it shows |
|---|---|
| `beastie` | FreeBSD's daemon, in the boot loader's colours |
| `orb` | the FreeBSD orb, as the boot loader draws it |
| `koru` | an unfurling fern frond, regrown at each login |
| `pohutukawa` | a pōhutukawa flower head over its leaves, regrown at each login |
| `sky` | the real sky over you right now: a 180° view from the horizon, facing a random compass point, with the brightest stars named |
| `moon` | tonight's phase as seen from where you are, and the next full or new moon |
| `year` | a dot for every day this year, Auckland's public holidays in gold, today ringed |
| `gulf` | a window onto the real Hauraki Gulf and Auckland's harbours, a different part each time |

`beastie` and `orb` read their art from the boot loader (`/boot/lua/gfx-*.lua`)
when masthead runs, so they appear only on FreeBSD. masthead does not copy the
art. The koru and pōhutukawa are drawn in half blocks with full colour, so they
need a truecolor terminal.

## The facts

Beside the picture, or under it when the terminal is too narrow: the OS and
version, uptime, load average, the jail count where `jls` exists, memory held by
programs as a percentage, and how full each ZFS pool is. The ZFS ARC is wired
memory that ZFS gives back under pressure, so it does not count as used.

A line whose source is missing is left out: a Mac has no pools. masthead needs no
root and runs in 10 to 20 ms.

## Install

```sh
go install github.com/jtrotsky/masthead@latest
```

It needs Go 1.27 or later and has no dependencies outside the standard library.
It builds for FreeBSD and macOS.

Then call it from your login profile (`~/.profile`, `~/.zprofile`):

```sh
command -v masthead >/dev/null && masthead
```

## Settings

| Variable | Effect |
|---|---|
| `MASTHEAD_PIECE` | Always show this piece, by name from the table above. |
| `MASTHEAD_LATLON` | Where you are, for the sky and moon, as `-36.85,174.76` (the default, Auckland). |
| `NO_COLOR` | Turn colour off ([no-color.org](https://no-color.org)). |

## Data

- **Stars:** the 904 stars brighter than magnitude 4.5 in the Yale Bright Star
  Catalogue, 5th revised edition (Hoffleit and Warren, 1991). `tools/stars.py`
  makes `stars_data.go` from `bsc5.dat`. Positions are J2000. The roughly 0.3°
  of precession since then is ignored.
- **Coast:** [Natural Earth](https://www.naturalearthdata.com) 10m land and minor
  islands, which are public domain, rasterised to cells about 1 km square.
  `tools/gulf.py` makes `gulf_data.go`.
- **Moon:** phase from the mean synodic month, measured from the new moon of
  6 January 2000. Good to about half a day.
- **Holidays:** the Holidays Act 2003 rules, including moving weekend holidays to
  the Monday. Matariki dates come from the schedule of Te Kāhui o Matariki Public
  Holiday Act 2022 (2026 to 2030 entered so far).
