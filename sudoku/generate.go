package sudoku

import (
	"fmt"
	"math/rand/v2"

	"github.com/cohesian-tools/gridy"
)

const (
	easyClues      = 40
	mediumClues    = 32
	easyAttempts   = 32
	mediumAttempts = 256
)

// Generate supports easy puzzles solved by naked singles and medium puzzles
// that also need hidden singles.
func (game Game) Generate(opts gridy.GenerateOptions) (gridy.Puzzle, error) {
	if err := opts.Level.Validate(); err != nil {
		return gridy.Puzzle{}, err
	}
	var targetClues, attempts int
	switch opts.Level {
	case gridy.Easy:
		targetClues, attempts = easyClues, easyAttempts
	case gridy.Medium:
		targetClues, attempts = mediumClues, mediumAttempts
	default:
		return gridy.Puzzle{}, fmt.Errorf("%w: %s for Sudoku", gridy.ErrUnsupportedLevel, opts.Level)
	}

	rng := rand.New(rand.NewPCG(uint64(opts.Seed), 0x9e3779b97f4a7c15))
	for attempt := 0; attempt < attempts; attempt++ {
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
			if clues == targetClues {
				break
			}
		}
		if clues != targetClues || !matchesLevel(problem, opts.Level) {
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
	return gridy.Puzzle{}, fmt.Errorf("%w: level %s, seed %d, limit %d", ErrGeneration, opts.Level, opts.Seed, attempts)
}

func matchesLevel(b board, level gridy.Level) bool {
	singles := solvesBySingles(b)
	if level == gridy.Easy {
		return singles
	}
	return !singles && solvesWithSingles(b, true)
}

func solvesBySingles(b board) bool {
	return solvesWithSingles(b, false)
}

func solvesWithSingles(b board, includeHidden bool) bool {
	for {
		i, candidates := b.next()
		if i == -1 {
			return true
		}
		if candidates == 0 {
			return false
		}
		if candidates&(candidates-1) != 0 {
			if !includeHidden {
				return false
			}
			i, candidates = b.hiddenSingle()
			if i < 0 {
				return false
			}
		}
		b.place(i, candidates)
	}
}

func (b *board) hiddenSingle() (int, mask) {
	var candidates [cellCount]mask
	for i, digit := range b.cells {
		if digit == 0 {
			candidates[i] = b.candidates(i)
		}
	}
	for group := 0; group < Size; group++ {
		var row, col, box [Size]int
		for i := 0; i < Size; i++ {
			row[i], col[i] = group*Size+i, i*Size+group
			boxRow := group/boxSize*boxSize + i/boxSize
			boxCol := group%boxSize*boxSize + i%boxSize
			box[i] = boxRow*Size + boxCol
		}
		for _, unit := range [3][Size]int{row, col, box} {
			var seen, repeated mask
			for _, i := range unit {
				repeated |= seen & candidates[i]
				seen |= candidates[i]
			}
			singles := seen &^ repeated
			if singles == 0 {
				continue
			}
			digit := singles & -singles
			for _, i := range unit {
				if candidates[i]&digit != 0 {
					return i, digit
				}
			}
		}
	}
	return -1, 0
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
