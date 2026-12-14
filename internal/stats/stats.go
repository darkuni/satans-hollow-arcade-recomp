// Package stats keeps the Satan's Hollow+ statistics and draws them in the
// side panels. It only watches the game (its RAM and which of its own
// routines run); it never changes how the game plays.
//
// Every score goes through one routine (6F61) with HL pointing at the award
// as five decimal digits, lowest first; the routine's caller says what
// happened: 2426 is an enemy shot down, anything else a bonus.
package stats

import (
	"encoding/json"
	"os"

	"github.com/darkuni/satans-hollow-arcade-recomp/internal/board"
)

// RAM the tracker reads (the board's battery RAM at $c000).
const (
	ramBases = 0xc39d // bases left, counting the one in play; 0 on the last
	ramOver  = 0xc634 // 0 once the game is over
	ramGame  = 0xc44f // 1 through a credited game (0 in the attract demo)
	ramScore = 0xc43c // 7 decimal digits, one a byte, highest first
	pcScore  = 0x6f61
	retKill  = 0x2426
)

// Counts are one set of totals (this game, or all games).
type Counts struct {
	Games     int
	Kills     int
	KillPts   int // points from shooting enemies
	BestKill  int // the most a single kill was worth
	Bonuses   int
	BonusPts  int
	Deaths    int
	BestKills int // most kills in one game
	BestScore int
}

// Tracker follows the game.
type Tracker struct {
	Game, Life Counts
	Active     bool
	Dirty      bool
	BaseKills  int // since this base came on

	b      *board.Board
	bases  byte
	over   byte
	inPlay bool
}

func New() *Tracker { return &Tracker{} }

// Score is the score as the game keeps it.
func (t *Tracker) Score() int {
	s := 0
	for i := 0; i < 7; i++ {
		d := int(t.b.Read(uint16(ramScore + i)))
		if d > 9 {
			return 0 // not set up yet
		}
		s = s*10 + d
	}
	return s
}

// Bases is the bases left, the one in play included.
func (t *Tracker) Bases() int { return int(t.b.Read(ramBases)) }

// Attach starts watching the board.
func (t *Tracker) Attach(b *board.Board) {
	t.b = b
	b.Watch(pcScore)
	b.OnPC = t.onPC
}

func (t *Tracker) both(f func(c *Counts)) {
	f(&t.Game)
	f(&t.Life)
	t.Dirty = true
}

func (t *Tracker) onPC(pc uint16) {
	if !t.Active {
		return
	}
	c := t.b.CPU()
	hl := uint16(c.H)<<8 | uint16(c.L)
	pts := 0
	for k := 4; k >= 0; k-- {
		pts = pts*10 + int(t.b.Read(hl+uint16(k))&15)
	}
	ret := uint16(t.b.Read(c.SP)) | uint16(t.b.Read(c.SP+1))<<8
	if ret == retKill {
		t.BaseKills++
		t.both(func(c *Counts) {
			c.Kills++
			c.KillPts += pts
			if pts > c.BestKill {
				c.BestKill = pts
			}
		})
		return
	}
	t.both(func(c *Counts) { c.Bonuses++; c.BonusPts += pts })
}

// Frame is called once per emulated field.
func (t *Tracker) Frame() {
	if t.b == nil {
		return
	}
	bases, over := t.b.Read(ramBases), t.b.Read(ramOver)
	credited := t.b.Read(ramGame) == 1
	if !t.inPlay && credited && bases >= 2 && bases <= 9 && t.bases == 0 {
		// a game started
		t.inPlay = true
		t.Game = Counts{}
		t.BaseKills = 0
		t.both(func(c *Counts) { c.Games++ })
	} else if t.inPlay {
		if bases < t.bases && t.bases < 3 || bases == t.bases && over == 0 && t.over != 0 {
			// a base lost (the first drop is the first base coming on)
			t.both(func(c *Counts) { c.Deaths++ })
			t.BaseKills = 0
		}
		if over == 0 && t.over != 0 || !credited {
			t.inPlay = false
		}
	}
	t.bases, t.over = bases, over
	t.Active = t.inPlay
	if !t.inPlay {
		return
	}
	sc := t.Score()
	for _, c := range []*Counts{&t.Game, &t.Life} {
		if sc > c.BestScore {
			c.BestScore = sc
			t.Dirty = true
		}
		if t.Game.Kills > c.BestKills {
			c.BestKills = t.Game.Kills
			t.Dirty = true
		}
	}
}

// Total is the all-time counts.
func (t *Tracker) Total() Counts { return t.Life }

type saved struct{ Life Counts }

// Save writes the all-time counts.
func (t *Tracker) Save(file string) error {
	d, err := json.MarshalIndent(saved{t.Life}, "", " ")
	if err != nil {
		return err
	}
	t.Dirty = false
	return os.WriteFile(file, d, 0o644)
}

// Load reads the all-time counts.
func (t *Tracker) Load(file string) {
	d, err := os.ReadFile(file)
	if err != nil {
		return
	}
	var s saved
	if json.Unmarshal(d, &s) == nil {
		t.Life = s.Life
	}
}
