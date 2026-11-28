package tango

import (
	"fmt"
	"math/rand/v2"

	"github.com/cohesian-tools/gridy"
)

const (
	easyGivens       = 6
	mediumGivens     = 4
	advancedGivens   = 2
	cluesPerKind     = 4
	easyAttempts     = 64
	mediumAttempts   = 256
	advancedAttempts = 2048
)

// Generate builds a unique board with eight edge clues at the requested level.
func (game Game) Generate(opts gridy.GenerateOptions) (gridy.Puzzle, error) {
	if err := opts.Level.Validate(); err != nil {
		return gridy.Puzzle{}, err
	}
	var targetGivens, attempts int
	var keepRemoval func(board) bool
	switch opts.Level {
	case gridy.Easy:
		targetGivens, attempts, keepRemoval = easyGivens, easyAttempts, solvesByPropagation
	case gridy.Medium:
		targetGivens, attempts, keepRemoval = mediumGivens, mediumAttempts, solvesByProbes
	case gridy.Hard, gridy.Expert:
		targetGivens, attempts, keepRemoval = advancedGivens, advancedAttempts, hasUniqueSolution
	default:
		return gridy.Puzzle{}, fmt.Errorf("%w: %s for Tango", gridy.ErrUnsupportedLevel, opts.Level)
	}

	rng := rand.New(rand.NewPCG(uint64(opts.Seed), 0x54616e676f))
	empty := newBoard(GeneratedSize)
	for attempt := 0; attempt < attempts; attempt++ {
		var answer board
		if empty.search(1, &answer, rng) == 0 {
			break
		}
		clues, ok := chooseClues(answer, rng)
		if !ok {
			continue
		}

		problem := answer
		problem.clues = clues
		remaining := GeneratedSize * GeneratedSize
		for _, i := range rng.Perm(remaining) {
			problem.cells[i] = either
			if !keepRemoval(problem) {
				problem.cells[i] = answer.cells[i]
				continue
			}
			remaining--
			if remaining == targetGivens {
				break
			}
		}
		if remaining != targetGivens || !matchesLevel(problem, opts.Level) || !hasUniqueSolution(problem) {
			continue
		}

		problemGrid, err := gridy.New(GeneratedSize, GeneratedSize)
		if err != nil {
			return gridy.Puzzle{}, err
		}
		problem.writeValues(&problemGrid)
		for i, cell := range problemGrid.Cells {
			problemGrid.Cells[i].Given = cell.Value != Empty
		}
		for _, clue := range clues {
			problemGrid.Edges = append(problemGrid.Edges, clue.edge(GeneratedSize))
		}

		solution := problemGrid.Clone()
		answer.writeValues(&solution)
		if err := game.CheckSolution(problemGrid, solution); err != nil {
			return gridy.Puzzle{}, err
		}
		return gridy.Puzzle{
			Game: Name, Level: opts.Level, Seed: &opts.Seed,
			Problem: problemGrid, Solution: &solution,
		}, nil
	}
	return gridy.Puzzle{}, fmt.Errorf("%w: level %s, seed %d, limit %d", ErrGeneration, opts.Level, opts.Seed, attempts)
}

func hasUniqueSolution(b board) bool {
	return b.search(2, nil, nil) == 1
}

func matchesLevel(b board, level gridy.Level) bool {
	switch level {
	case gridy.Easy:
		return solvesByPropagation(b)
	case gridy.Medium:
		return !solvesByPropagation(b) && solvesByProbes(b)
	case gridy.Hard, gridy.Expert:
		solved, _, nestedProbes := b.deduce(2)
		return solved && (level == gridy.Hard && nestedProbes == 1 ||
			level == gridy.Expert && nestedProbes >= 2)
	default:
		return false
	}
}

func solvesByPropagation(b board) bool {
	return b.propagate() && b.firstOpen() == -1
}

func solvesByProbes(b board) bool {
	solved, _, _ := b.deduce(1)
	return solved
}

func (b *board) deduce(depth int) (solved, possible bool, nestedProbes int) {
	for {
		if !b.propagate() {
			return false, false, nestedProbes
		}
		if b.firstOpen() == -1 {
			return true, true, nestedProbes
		}
		if depth >= 1 && b.forceByContradiction(0) {
			continue
		}
		if depth < 2 || !b.forceByContradiction(1) {
			return false, true, nestedProbes
		}
		nestedProbes++
	}
}

func (b *board) forceByContradiction(depth int) bool {
	for i, value := range b.cells[:b.size*b.size] {
		if value != either {
			continue
		}
		// An impossible symbol proves its opposite. The trial uses one
		// fewer level of nested probes than the current deduction.
		for _, trial := range [2]domain{hollow, solid} {
			candidate := *b
			candidate.cells[i] = trial
			if _, possible, _ := candidate.deduce(depth); !possible {
				b.cells[i] = either &^ trial
				return true
			}
		}
	}
	return false
}

func chooseClues(answer board, rng *rand.Rand) ([]clue, bool) {
	size := answer.size
	var equal, unequal []clue
	add := func(first, second int) {
		if answer.cells[first] == answer.cells[second] {
			equal = append(equal, clue{first: first, second: second, relation: gridy.Equal})
		} else {
			unequal = append(unequal, clue{first: first, second: second, relation: gridy.Unequal})
		}
	}
	for row := 0; row < size; row++ {
		for col := 0; col < size; col++ {
			i := row*size + col
			if col+1 < size {
				add(i, i+1)
			}
			if row+1 < size {
				add(i, i+size)
			}
		}
	}
	if len(equal) < cluesPerKind || len(unequal) < cluesPerKind {
		return nil, false
	}
	rng.Shuffle(len(equal), func(i, j int) { equal[i], equal[j] = equal[j], equal[i] })
	rng.Shuffle(len(unequal), func(i, j int) { unequal[i], unequal[j] = unequal[j], unequal[i] })
	return append(equal[:cluesPerKind:cluesPerKind], unequal[:cluesPerKind]...), true
}
