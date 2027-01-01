package engine

import (
	"math"
)

// CalcXP calculates the XP required for a level using a power curve.
//
// 🔵 a rate of 0 is linear and a rate of 1 is quadratic
func CalcXP(level, baseXP int, rate float64) int {
	return baseXP + int(math.Pow(float64(level), rate+1))
}

// CalcMonsterXp calculates the XP awarded for defeating a monster based on
// the level difference between the player and the monster. XP increases
// linearly when defeating higher-level monsters and decreases linearly
// when defeating lower-level monsters.
func CalcMonsterXp(playerLevel, monsterLevel, monsterXp int) int {
	// How quickly diminishing returns add up when a player out-levels a
	// monster. Larger = faster reduction. At 0.15, the player has ~5
	// levels of meaningful XP gains above the monster level.
	const xpReducer = 0.15

	// How quickly xp increases when a monster out-levels a player.
	// Larger = faster gains. At 0.30 & a 5 level difference, the
	// player will gain 2.5x the normal XP.
	const xpMultiplier = 0.30

	switch {
	case playerLevel > monsterLevel:
		return max(0, int(float64(monsterXp)*(1-(float64(playerLevel-monsterLevel)*xpReducer))))
	case monsterLevel > playerLevel:
		return monsterXp + int(float64(monsterXp)*float64(monsterLevel-playerLevel)*xpMultiplier)
	default:
		return monsterXp
	}
}

// CalcXPToLevel calculates the XP required to go from
// currentLevel to goalLevel.
func CalcXPToLevel(currentLevel, goalLevel, baseXP int, rate float64) int {
	if currentLevel >= goalLevel {
		panic("cannot calculate a starting level > level end")
	}
	xpSum := 0
	for l := range goalLevel - currentLevel {
		l += currentLevel
		xpSum += CalcXP(l+1, baseXP, rate)
	}
	return xpSum
}
