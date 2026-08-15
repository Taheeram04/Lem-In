package farm

import "testing"


func assertNoCollisions(t *testing.T, sim *Simulation, start, end string) {
	t.Helper()
	for turnIdx, moves := range sim.Turns {
		occupied := map[string]bool{}
		for _, m := range moves {
			if m.Room == end {
				continue // end room can hold any number of ants
			}
			if occupied[m.Room] {
				t.Fatalf("turn %d: room %q entered by more than one ant", turnIdx+1, m.Room)
			}
			occupied[m.Room] = true
		}
	}
}

func TestSimulateSinglePathSpacing(t *testing.T) {
	c := &Colony{AntCount: 3, Start: "start", End: "end"}
	paths := [][]string{{"start", "a", "end"}}
	sim := Simulate(c, paths)

	assertNoCollisions(t, sim, c.Start, c.End)

	if len(sim.Turns) != 4 {
		t.Fatalf("expected 4 turns for 3 ants on a 2-step path, got %d", len(sim.Turns))
	}
}

func TestSimulateEveryAntArrives(t *testing.T) {
	c := &Colony{AntCount: 7, Start: "start", End: "end"}
	paths := [][]string{
		{"start", "a", "end"},
		{"start", "b", "c", "end"},
	}
	sim := Simulate(c, paths)
	assertNoCollisions(t, sim, c.Start, c.End)

	arrived := map[int]bool{}
	for _, moves := range sim.Turns {
		for _, m := range moves {
			if m.Room == c.End {
				arrived[m.Ant] = true
			}
		}
	}
	if len(arrived) != c.AntCount {
		t.Fatalf("expected all %d ants to arrive, got %d", c.AntCount, len(arrived))
	}
}

func TestAssignAntsBalancesAcrossPaths(t *testing.T) {
	paths := [][]string{
		{"start", "a", "end"},      // 2 steps
		{"start", "b", "c", "end"}, // 3 steps
	}
	pathOfAnt, slotOfAnt := assignAnts(4, paths)
	// Expect the shorter path to receive more ants since it's cheaper.
	countShort, countLong := 0, 0
	for ant := 1; ant <= 4; ant++ {
		if pathOfAnt[ant] == 0 {
			countShort++
		} else {
			countLong++
		}
	}
	if countShort < countLong {
		t.Errorf("expected shorter path to get at least as many ants: short=%d long=%d", countShort, countLong)
	}
	_ = slotOfAnt
}
