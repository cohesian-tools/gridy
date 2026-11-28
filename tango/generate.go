package tango

import (
	"fmt"
	"math/rand/v2"

	"github.com/cohesian-tools/gridy"
)

const (
	easyGivens   = 6
	cluesPerKind = 4
	maxAttempts  = 64
)

// Generate builds a unique 6×6 board with six givens and eight edge clues.
// An easy board can be completed by constraint propagation alone.
func (game Game) Generate(opts gridy.GenerateOptions) (gridy.Puzzle, error) {
	if err := opts.Level.Validate(); err != nil {
		return gridy.Puzzle{}, err
	}
	if opts.Level != gridy.Easy {
		return gridy.Puzzle{}, fmt.Errorf("%w: %s for Tango", gridy.ErrUnsupportedLevel, opts.Level)
	}

	rng := rand.New(rand.NewPCG(uint64(opts.Seed), 0x54616e676f))
	empty := newBoard(GeneratedSize)
	for attempt := 0; attempt < maxAttempts; attempt++ {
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
			propagated := problem
			if !propagated.propagate() || propagated.firstOpen() != -1 {
				problem.cells[i] = answer.cells[i]
				continue
			}
			remaining--
			if remaining == easyGivens {
				break
			}
		}
		if remaining != easyGivens || problem.search(2, nil, nil) != 1 {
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
	return gridy.Puzzle{}, fmt.Errorf("%w: level %s, seed %d, limit %d", ErrGeneration, opts.Level, opts.Seed, maxAttempts)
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
