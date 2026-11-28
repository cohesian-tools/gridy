package tango

import (
	"fmt"
	"math/rand/v2"

	"github.com/cohesian-tools/gridy"
)

const (
	easyGivens     = 6
	mediumGivens   = 4
	cluesPerKind   = 4
	easyAttempts   = 64
	mediumAttempts = 256
)

// Generate builds a unique 6×6 board with eight edge clues. Easy boards use
// constraint propagation and medium boards also need a contradiction probe.
func (game Game) Generate(opts gridy.GenerateOptions) (gridy.Puzzle, error) {
	if err := opts.Level.Validate(); err != nil {
		return gridy.Puzzle{}, err
	}
	var targetGivens, attempts int
	var canDeduce func(board) bool
	switch opts.Level {
	case gridy.Easy:
		targetGivens, attempts, canDeduce = easyGivens, easyAttempts, solvesByPropagation
	case gridy.Medium:
		targetGivens, attempts, canDeduce = mediumGivens, mediumAttempts, solvesByProbes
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
			if !canDeduce(problem) {
				problem.cells[i] = answer.cells[i]
				continue
			}
			remaining--
			if remaining == targetGivens {
				break
			}
		}
		if remaining != targetGivens ||
			(opts.Level == gridy.Medium && solvesByPropagation(problem)) ||
			problem.search(2, nil, nil) != 1 {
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

func solvesByPropagation(b board) bool {
	return b.propagate() && b.firstOpen() == -1
}

func solvesByProbes(b board) bool {
	for b.propagate() {
		if b.firstOpen() == -1 {
			return true
		}
		if !b.forceByContradiction() {
			return false
		}
	}
	return false
}

func (b *board) forceByContradiction() bool {
	for i, value := range b.cells[:b.size*b.size] {
		if value != either {
			continue
		}
		// Apply ordinary propagation under a single assumption. A dead
		// end proves the opposing symbol without a recursive search.
		for _, trial := range [2]domain{hollow, solid} {
			candidate := *b
			candidate.cells[i] = trial
			if !candidate.propagate() {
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
