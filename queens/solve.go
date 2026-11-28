package queens

import (
	"math/bits"
	"math/rand/v2"

	"github.com/cohesian-tools/gridy"
)

type mask uint16

type placement [maxSize]mask

type board struct {
	size    int
	regions [maxSize * maxSize]int
	placed  placement
}

// Solve preserves the grid and returns the first completion in row/column
// order when the puzzle is ambiguous.
func (Game) Solve(problem gridy.Grid) (gridy.Grid, error) {
	b, err := readBoard(problem)
	if err != nil {
		return gridy.Grid{}, err
	}
	var answer placement
	if b.search(1, &answer, nil) == 0 {
		return gridy.Grid{}, ErrUnsolvable
	}
	solution := problem.Clone()
	writeQueens(&solution, answer)
	return solution, nil
}

// CountSolutions returns 0, 1, or 2. It stops once it finds a second solution.
func (Game) CountSolutions(problem gridy.Grid) (int, error) {
	b, err := readBoard(problem)
	if err != nil {
		return 0, err
	}
	return b.search(2, nil, nil), nil
}

func (b board) search(limit int, answer *placement, rng *rand.Rand) int {
	var current placement
	var visit func(row, remaining int, columns, regions, previous mask) int
	visit = func(row, remaining int, columns, regions, previous mask) int {
		if row == b.size {
			if answer != nil {
				*answer = current
			}
			return 1
		}

		candidates := all(b.size) &^ (columns | nextTo(previous))
		if fixed := b.placed[row]; fixed != 0 {
			candidates &= fixed
		}
		count := 0
		for candidates != 0 && count < remaining {
			column := pick(candidates, rng)
			candidates &^= column
			region := mask(1) << b.regions[row*b.size+columnIndex(column)]
			if regions&region != 0 {
				continue
			}
			current[row] = column
			count += visit(row+1, remaining-count, columns|column, regions|region, column)
		}
		return count
	}
	return visit(0, limit, 0, 0, 0)
}

func writeQueens(grid *gridy.Grid, answer placement) {
	for row, column := range answer[:grid.Rows] {
		grid.Cells[row*grid.Cols+columnIndex(column)].Value = 1
	}
}

func pick(candidates mask, rng *rand.Rand) mask {
	if rng != nil {
		for skip := rng.IntN(bits.OnesCount16(uint16(candidates))); skip > 0; skip-- {
			candidates &= candidates - 1
		}
	}
	return candidates & -candidates
}

func all(size int) mask {
	return (mask(1) << size) - 1
}

func nextTo(column mask) mask {
	return column<<1 | column>>1
}

func columnIndex(column mask) int {
	return bits.TrailingZeros16(uint16(column))
}
