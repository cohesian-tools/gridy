package sudoku

import (
	"fmt"
	"math/rand/v2"

	"github.com/cohesian-tools/gridy"
)

const (
	easyClues   = 40
	maxAttempts = 32
)

// Generate supports easy puzzles with 40 clues and a full naked-single solve.
// This is a reproducible classification heuristic for the MVP.
func (game Game) Generate(opts gridy.GenerateOptions) (gridy.Puzzle, error) {
	if err := opts.Level.Validate(); err != nil {
		return gridy.Puzzle{}, err
	}
	if opts.Level != gridy.Easy {
		return gridy.Puzzle{}, fmt.Errorf("%w: %s for Sudoku", gridy.ErrUnsupportedLevel, opts.Level)
	}

	rng := rand.New(rand.NewPCG(uint64(opts.Seed), 0x9e3779b97f4a7c15))
	for attempt := 0; attempt < maxAttempts; attempt++ {
		var empty, solved board
		if empty.search(1, &solved, rng) == 0 {
			return gridy.Puzzle{}, ErrGeneration
		}
		problem := solved
		clues := cellCount
		for _, i := range rng.Perm(cellCount) {
			digit := problem.cells[i]
			problem.remove(i, digit)
			if problem.search(2, nil, nil) != 1 {
				problem.place(i, digit)
				continue
			}
			clues--
			if clues == easyClues {
				break
			}
		}
		if clues != easyClues || !solvesBySingles(problem) {
			continue
		}

		problemGrid, err := gridy.New(Size, Size)
		if err != nil {
			return gridy.Puzzle{}, err
		}
		problemGrid.Edges = boxEdges()
		problem.writeValues(&problemGrid)
		for i := range problemGrid.Cells {
			problemGrid.Cells[i].Given = problemGrid.Cells[i].Value != 0
		}
		solutionGrid := problemGrid.Clone()
		solved.writeValues(&solutionGrid)
		if err := game.CheckSolution(problemGrid, solutionGrid); err != nil {
			return gridy.Puzzle{}, err
		}
		return gridy.Puzzle{
			Game: Name, Level: opts.Level, Seed: &opts.Seed,
			Problem: problemGrid, Solution: &solutionGrid,
		}, nil
	}
	return gridy.Puzzle{}, fmt.Errorf("%w: level %s, seed %d, limit %d", ErrGeneration, opts.Level, opts.Seed, maxAttempts)
}

func solvesBySingles(b board) bool {
	for {
		i, candidates := b.next()
		if i == -1 {
			return true
		}
		if candidates == 0 || candidates&(candidates-1) != 0 {
			return false
		}
		b.place(i, candidates)
	}
}

func boxEdges() []gridy.Edge {
	edges := make([]gridy.Edge, 0, 4*Size)
	for line := boxSize; line < Size; line += boxSize {
		for i := 0; i < Size; i++ {
			edges = append(edges,
				gridy.Edge{
					EdgeKey:  gridy.EdgeKey{Row: line, Col: i, Orientation: gridy.Horizontal},
					Boundary: BoxBoundary,
				},
				gridy.Edge{
					EdgeKey:  gridy.EdgeKey{Row: i, Col: line, Orientation: gridy.Vertical},
					Boundary: BoxBoundary,
				},
			)
		}
	}
	return edges
}
