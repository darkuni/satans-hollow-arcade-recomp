package cabinet

import (
	"os"
	"testing"

	"github.com/darkuni/satans-hollow-arcade-recomp/internal/achieve"
	"github.com/darkuni/satans-hollow-arcade-recomp/internal/assets"
	"github.com/darkuni/satans-hollow-arcade-recomp/internal/board"
	"github.com/darkuni/satans-hollow-arcade-recomp/internal/stats"
)

// TestAchievementsPlay runs a scripted game (bases held) and lists what
// unlocks, and when. ROM: $ROM_ZIP.
func TestAchievementsPlay(t *testing.T) {
	zip := os.Getenv("ROM_ZIP")
	if zip == "" {
		t.Skip("ROM_ZIP not set")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	r, err := assets.Load(zip)
	if err != nil {
		t.Fatal(err)
	}
	b := board.New(r)
	a := &Cabinet{b: b, tr: stats.New()}
	a.tr.Attach(b)
	a.ach = achieve.New(achievementGame, achievementList, nil)
	for f := 0; f < 40000; f++ {
		b.IP0, b.IP1 = 0xff, 0xff
		switch {
		case f >= 300 && f < 306:
			b.IP0 &^= board.Coin1
		case f >= 400 && f < 406:
			b.IP0 &^= board.Start1
		}
		if f > 500 {
			if (f/50)%2 == 0 {
				b.IP1 &^= board.Left
			} else {
				b.IP1 &^= board.Right
			}
			if f%10 < 3 {
				b.IP1 &^= board.Fire
			}
			if f%400 < 20 {
				b.IP1 &^= board.Shield
			}
		}
		b.RunField()
		b.DrainSamples()
		a.tr.Frame()
		before := map[int]bool{}
		for _, d := range achievementList {
			before[d.ID] = a.ach.Has(d.ID)
		}
		a.updateAchievements()
		for _, d := range achievementList {
			if a.ach.Has(d.ID) && !before[d.ID] {
				t.Logf("field %5d score %d: %s", f, a.tr.Score(), d.Title)
			}
		}
		if f%6000 == 5999 {
			t.Logf("field %d counts %+v", f, a.tr.Game)
		}
	}
	t.Logf("all time %+v", a.tr.Life)
	n, total, p, all := a.ach.Count()
	t.Logf("%d / %d achievements, %d / %d points", n, total, p, all)
}
