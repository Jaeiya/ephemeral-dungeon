package engine

import "math"

// CalcXP calculates the XP required for a level using a power curve.
//
// 🔵 a rate of 0 is linear and a rate of 1 is quadratic
func CalcXP(level, baseXP int, rate float64) int {
	return baseXP + int(math.Pow(float64(level), rate+1))
}

func CalcMonsterXp(playerLevel, monsterLevel, monsterXp int) int {
	// How quickly diminishing returns add up when a player
	// out-levels a monster. Larger = quicker. At 0.15, the
	// the player has 5 levels of meaningful xp gains
	// above the monster level.
	const deprecator = 0.15

	if playerLevel > monsterLevel {
		return max(0, int(float64(monsterXp)*(1-(float64(playerLevel-monsterLevel)*deprecator))))
	}

	levelRatio := float64(monsterLevel) / float64(playerLevel)
	return int(math.Floor(levelRatio * float64(monsterXp)))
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
