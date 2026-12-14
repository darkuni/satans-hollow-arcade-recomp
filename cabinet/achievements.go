package cabinet

import (
	"github.com/darkuni/satans-hollow-arcade-recomp/internal/achieve"
)

// Satan's Hollow's achievements are MonroeWorld's own set. The counts come
// from the Satan's Hollow+ tracker, which follows the game's own scoring
// calls.
const achievementGame = "shollow"

var achievementList = []achieve.Def{
	{ID: 1, Title: "First Blood", Desc: "Shoot down an enemy", Points: 3},
	{ID: 2, Title: "Gargoyle Hunter", Desc: "Shoot down 25 enemies in one game", Points: 10},
	{ID: 3, Title: "Hellfire", Desc: "Shoot down 100 enemies in one game", Points: 25},
	{ID: 4, Title: "Big Game", Desc: "Shoot down an enemy worth 500 or more", Points: 5},
	{ID: 5, Title: "Bonus Points", Desc: "Earn a bonus", Points: 5},
	{ID: 6, Title: "Untouchable", Desc: "Score 5,000 without losing a base", Points: 10},
	{ID: 7, Title: "Ten Grand", Desc: "Score 10,000", Points: 5},
	{ID: 8, Title: "Devil's Due", Desc: "Score 25,000", Points: 10},
	{ID: 9, Title: "Hollow Victory", Desc: "Score 50,000", Points: 25},
}

type achRun struct {
	started bool
}

// stockDIPs: the game's difficulty options live in its battery RAM, not in
// switches; any switch setting counts.
func (a *Cabinet) stockDIPs() (bool, string) { return true, "" }

func (a *Cabinet) checkAchievements() {
	c := a.tr.Game
	score := a.tr.Score()
	if c.Kills >= 1 {
		a.ach.Unlock(1)
	}
	if c.Kills >= 25 {
		a.ach.Unlock(2)
	}
	if c.Kills >= 100 {
		a.ach.Unlock(3)
	}
	if c.BestKill >= 500 {
		a.ach.Unlock(4)
	}
	if c.Bonuses >= 1 {
		a.ach.Unlock(5)
	}
	if score >= 5000 && c.Deaths == 0 {
		a.ach.Unlock(6)
	}
	if score >= 10000 {
		a.ach.Unlock(7)
	}
	if score >= 25000 {
		a.ach.Unlock(8)
	}
	if score >= 50000 {
		a.ach.Unlock(9)
	}
}
