package farm

import "sort"

// Move represents a single ant stepping into a single room during one turn.
type Move struct {
	Ant  int
	Room string
}


type Simulation struct {
	Turns [][]Move
}


func assignAnts(antCount int, paths [][]string) (pathOfAnt []int, slotOfAnt []int) {
	steps := make([]int, len(paths))
	count := make([]int, len(paths))
	for i, p := range paths {
		steps[i] = len(p) - 1
	}

	pathOfAnt = make([]int, antCount+1) // 1-indexed
	slotOfAnt = make([]int, antCount+1)

	for ant := 1; ant <= antCount; ant++ {
		best := -1
		bestFinish := 0
		for i := range paths {
			finish := count[i] + steps[i]
			if best == -1 || finish < bestFinish {
				best = i
				bestFinish = finish
			}
		}
		pathOfAnt[ant] = best
		slotOfAnt[ant] = count[best]
		count[best]++
	}
	return
}


func Simulate(c *Colony, paths [][]string) *Simulation {
	pathOfAnt, slotOfAnt := assignAnts(c.AntCount, paths)

	totalTurns := 0
	for ant := 1; ant <= c.AntCount; ant++ {
		p := pathOfAnt[ant]
		steps := len(paths[p]) - 1
		finish := slotOfAnt[ant] + steps
		if finish > totalTurns {
			totalTurns = finish
		}
	}

	sim := &Simulation{Turns: make([][]Move, totalTurns)}

	for ant := 1; ant <= c.AntCount; ant++ {
		p := pathOfAnt[ant]
		path := paths[p]
		steps := len(path) - 1
		slot := slotOfAnt[ant]

		for s := 1; s <= steps; s++ {
			turn := slot + s // 1-indexed turn number
			room := path[s]
			sim.Turns[turn-1] = append(sim.Turns[turn-1], Move{Ant: ant, Room: room})
		}
	}

	for _, moves := range sim.Turns {
		sort.Slice(moves, func(i, j int) bool { return moves[i].Ant < moves[j].Ant })
	}

	return sim
}
