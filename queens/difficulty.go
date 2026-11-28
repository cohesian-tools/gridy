package queens

import (
	"math/bits"

	"github.com/cohesian-tools/gridy"
)

func matchesLevel(b board, level gridy.Level) bool {
	switch level {
	case gridy.Easy:
		return solvesBySingles(b)
	case gridy.Medium:
		return !solvesBySingles(b) && solvesWithElimination(b, true)
	case gridy.Hard, gridy.Expert:
		rules := newDeductionRules(b)
		solved, probes := rules.deduceWithProbes(newDeductionState())
		return solved && (level == gridy.Hard && probes == 1 ||
			level == gridy.Expert && probes >= 2)
	default:
		return false
	}
}

func solvesBySingles(b board) bool {
	return solvesWithElimination(b, false)
}

func solvesWithElimination(b board, allowElimination bool) bool {
	rules := newDeductionRules(b)
	state := newDeductionState()
	solved, _ := rules.reduce(&state, allowElimination)
	return solved
}

// The generated 7×7 layouts fit in a uint64.
type deductionRules struct {
	units      [3 * GeneratedSize]uint64
	conflicts  [GeneratedSize * GeneratedSize]uint64
	membership [GeneratedSize * GeneratedSize]uint32
}

type deductionState struct {
	open    uint64
	covered uint32
}

func newDeductionState() deductionState {
	return deductionState{open: (uint64(1) << (GeneratedSize * GeneratedSize)) - 1}
}

func newDeductionRules(b board) deductionRules {
	const size = GeneratedSize
	var rules deductionRules
	for i, region := range b.regions[:size*size] {
		cell := uint64(1) << i
		for _, unit := range [3]int{i / size, size + i%size, 2*size + region} {
			rules.units[unit] |= cell
			rules.membership[i] |= 1 << unit
		}
	}
	for i := range rules.conflicts {
		row, col := i/size, i%size
		rules.conflicts[i] = rules.units[row] | rules.units[size+col] | rules.units[2*size+b.regions[i]]
		for r := max(0, row-1); r <= min(size-1, row+1); r++ {
			for c := max(0, col-1); c <= min(size-1, col+1); c++ {
				rules.conflicts[i] |= 1 << (r*size + c)
			}
		}
	}
	return rules
}

func (rules *deductionRules) place(state *deductionState, i int) {
	state.covered |= rules.membership[i]
	state.open &^= rules.conflicts[i]
}

func (rules *deductionRules) reduce(state *deductionState, allowElimination bool) (solved, possible bool) {
	const allUnits = (1 << (3 * GeneratedSize)) - 1
	for state.covered != allUnits {
		var single uint64
		for unit, members := range rules.units {
			if state.covered&(1<<unit) != 0 {
				continue
			}
			options := members & state.open
			if options == 0 {
				return false, false
			}
			if options&(options-1) == 0 {
				single = options
				break
			}
		}
		if single == 0 {
			if !allowElimination {
				return false, true
			}
			remaining := rules.eliminateUnitConflicts(*state)
			if remaining == state.open {
				return false, true
			}
			state.open = remaining
			continue
		}
		rules.place(state, bits.TrailingZeros64(single))
	}
	return true, true
}

func (rules *deductionRules) eliminateUnitConflicts(state deductionState) uint64 {
	var eliminated uint64
	for unit, members := range rules.units {
		if state.covered&(1<<unit) != 0 {
			continue
		}
		// This unit needs a queen in one of its candidates. Any cell
		// conflicting with every candidate can be eliminated.
		choices := members & state.open
		blocked := state.open &^ choices
		for remaining := choices; remaining != 0 && blocked != 0; remaining &= remaining - 1 {
			blocked &= rules.conflicts[bits.TrailingZeros64(remaining)]
		}
		eliminated |= blocked
	}
	return state.open &^ eliminated
}

func (rules *deductionRules) deduceWithProbes(state deductionState) (solved bool, probes int) {
	for {
		solved, possible := rules.reduce(&state, true)
		if solved || !possible {
			return solved, probes
		}
		// A queen placement that leads to a contradiction can be removed.
		var rejected uint64
		for open := state.open; open != 0; open &= open - 1 {
			trial := state
			rules.place(&trial, bits.TrailingZeros64(open))
			if _, possible := rules.reduce(&trial, true); !possible {
				rejected = open & -open
				break
			}
		}
		if rejected == 0 {
			return false, probes
		}
		state.open &^= rejected
		probes++
	}
}
