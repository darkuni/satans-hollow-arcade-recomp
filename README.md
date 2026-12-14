# Satan's Hollow+ - widescreen native port

Bally Midway's 1981 Satan's Hollow as a native Go + Ebitengine program, re-laid-out for 16:9 with side-panel
statistics, achievements, saved battery RAM (high scores and the game's own settings) and the PCB's DIP switches on
screen.

![Satan's Hollow+ in widescreen, with the stats panels](docs/screenshot.png)

## How it works (honest version)

This is **not** a routine-by-routine rewrite. It is a native Go port of the whole MCR board set, following MAME's
`mcr` driver:

- the 90010 CPU board: a Z80 at 2.5 MHz with its Z80 CTC and the interrupt daisy chain;
- the 32x30 tilemap of 16x16 tiles, which also holds the palette;
- the 91399 video gen's 32x32 sprites, ORed together over the tiles as the hardware does;
- the battery RAM;
- the SSIO sound board: its own Z80 and two AY-3-8910s, with the duty-cycle volume PROM.

The original ROMs run unmodified on top of it. The ROMs are never included and are loaded at runtime.

## Files you need

**shollow.zip** - your own copy of the MAME `shollow` set. Put it next to the program, in a `roms` folder, the
working directory or your home folder, or drag it onto the exe. Files are matched by CRC.

## Controls

| Key | Action |
| --- | --- |
| Left / Right | Move |
| Z / Space / Left Ctrl | Fire |
| X / Up / Left Alt | Shield (and building the bridge) |
| 5 / 6 | Coin |
| 1 / 2 | Start |
| L | Widescreen / original upright |
| P | Panels on / off |
| Tab | DIP switches |
| F3 | Reset |
| F11 | Full screen |
| Esc | Quit |

**Gamepad:**

| Button | Action |
| --- | --- |
| D-pad / left stick | Move |
| A | Fire |
| B | Shield |
| Select | Coin |
| Start | 1 player |
| X or Y | 2 players |
| Right bumper | Change view |
| Left bumper | Panels |
| Left stick click | DIP switches |
| Right stick click | Reset |
| Hold Select + Start | Quit |

## Widescreen and the Plus panels

The board's 512x480 picture is turned upright and shown at 240x256 (each pixel the average of four) in the middle
of a 456x256 canvas. The score, high score and shield read-outs that the game draws into the scenery move into the
left bar; the scenery beside them fills their place.

The panels show:

- **This game:** enemies shot down, the points they were worth, the best single kill, bonuses, bases lost.
- **This base:** enemies shot down since this base came on, and bases left.
- **All time:** games, best score, enemies, best in a game, best kill, bonuses, bases lost. Saved in `stats.json`.

The counts come from the game's own scoring routine and the routine that calls it.

## Achievements

Nine MonroeWorld achievements:

- shoot down an enemy, 25 in a game and 100 in a game;
- an enemy worth 500 or more;
- a bonus;
- 5,000 points without losing a base;
- 10,000, 25,000 and 50,000 points.

Progress is shared with MonroeWorld's Arcade++.

## Battery RAM and settings

The board's battery RAM holds the high score table and the game's own options (lives, bonus, difficulty: set
them in the game's service menu, F1 or the test switch). It is saved and put back at start up. "Reset high scores"
in Arcade++ clears it.

## Building

```
go build ./cmd/shollow
```

Windows builds need no C compiler. Linux needs `libgl1-mesa-dev xorg-dev libasound2-dev`.

Development tools:

- `cmd/explore` - headless play, RAM recording, PC and write watches.
- `cmd/upshot` - PNGs; `WIDE=1` for the widescreen layout.
