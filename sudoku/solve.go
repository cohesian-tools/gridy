package sudoku

import (
	"math/bits"
	"math/rand/v2"

	"github.com/cohesian-tools/gridy"
)

type mask uint16

const allDigits mask = (1 << Size) - 1

type board struct {
	cells      [cellCount]mask
	rows, cols [Size]mask
	boxes      [Size]mask
}

// Solve returns the first completion in deterministic search order for
// ambiguous puzzles. It leaves the input and its visual metadata untouched.
func (Game) Solve(problem gridy.Grid) (gridy.Grid, error) {
	start, err := readBoard(problem)
	if err != nil {
		return gridy.Grid{}, err
	}
	var answer board
	if start.search(1, &answer, nil) == 0 {
		return gridy.Grid{}, ErrUnsolvable
	}
	solution := problem.Clone()
	answer.writeValues(&solution)
	return solution, nil
}

// CountSolutions returns 0 for an unsolvable grid, 1 for a unique grid,
// or 2 as soon as a second solution is found.
func (Game) CountSolutions(problem gridy.Grid) (int, error) {
	start, err := readBoard(problem)
	if err != nil {
		return 0, err
	}
	return start.search(2, nil, nil), nil
}

func boxAt(row, col int) int {
	return (row/boxSize)*boxSize + col/boxSize
}

func (b *board) candidates(i int) mask {
	row, col := i/Size, i%Size
	return allDigits &^ (b.rows[row] | b.cols[col] | b.boxes[boxAt(row, col)])
}

func (b *board) place(i int, digit mask) {
	row, col := i/Size, i%Size
	b.cells[i] = digit
	b.rows[row] |= digit
	b.cols[col] |= digit
	b.boxes[boxAt(row, col)] |= digit
}

func (b *board) remove(i int, digit mask) {
	row, col := i/Size, i%Size
	b.cells[i] = 0
	b.rows[row] &^= digit
	b.cols[col] &^= digit
	b.boxes[boxAt(row, col)] &^= digit
}

// next selects an empty cell with the fewest candidates. An index of -1
// means solved. An empty candidate set means this branch is inconsistent.
func (b *board) next() (int, mask) {
	index, bestCount := -1, Size+1
	var best mask
	for i, digit := range b.cells {
		if digit != 0 {
			continue
		}
		candidates := b.candidates(i)
		count := bits.OnesCount16(uint16(candidates))
		if count == 0 {
			return i, 0
		}
		if count < bestCount {
			index, best, bestCount = i, candidates, count
		}
	}
	return index, best
}

func (b *board) search(limit int, answer *board, rng *rand.Rand) int {
	i, candidates := b.next()
	if i == -1 {
		if answer != nil {
			*answer = *b
		}
		return 1
	}

	count := 0
	for candidates != 0 && count < limit {
		digit := pickDigit(candidates, rng)
		candidates &^= digit
		b.place(i, digit)
		count += b.search(limit-count, answer, rng)
		b.remove(i, digit)
	}
	return count
}

func pickDigit(candidates mask, rng *rand.Rand) mask {
	if rng != nil {
		for skip := rng.IntN(bits.OnesCount16(uint16(candidates))); skip > 0; skip-- {
			candidates &= candidates - 1
		}
	}
	return candidates & -candidates
}

func (b *board) writeValues(grid *gridy.Grid) {
	for i, digit := range b.cells {
		var value gridy.Value
		if digit != 0 {
			value = gridy.Value(bits.TrailingZeros16(uint16(digit)) + 1)
		}
		grid.Cells[i].Value = value
	}
}
