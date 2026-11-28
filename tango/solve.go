package tango

import (
	"math/bits"
	"math/rand/v2"

	"github.com/cohesian-tools/gridy"
)

type domain uint8

const (
	hollow domain = 1 << iota
	solid
	either = hollow | solid
)

type board struct {
	size     int
	cells    [maxSize * maxSize]domain
	patterns [][maxSize]domain
	clues    []clue
}

func newBoard(size int) board {
	b := board{size: size, patterns: linePatterns(size)}
	for i := range b.cells[:size*size] {
		b.cells[i] = either
	}
	return b
}

// Solve returns the first completion in deterministic search order and leaves
// the problem unchanged. Ambiguous puzzles may have other completions.
func (Game) Solve(problem gridy.Grid) (gridy.Grid, error) {
	b, err := readBoard(problem)
	if err != nil {
		return gridy.Grid{}, err
	}
	var answer board
	if b.search(1, &answer, nil) == 0 {
		return gridy.Grid{}, ErrUnsolvable
	}

	solution := problem.Clone()
	answer.writeValues(&solution)
	return solution, nil
}

// CountSolutions returns 0, 1, or 2 and stops at a second completion.
func (Game) CountSolutions(problem gridy.Grid) (int, error) {
	b, err := readBoard(problem)
	if err != nil {
		return 0, err
	}
	return b.search(2, nil, nil), nil
}

func linePatterns(size int) [][maxSize]domain {
	var patterns [][maxSize]domain
	all := uint(1<<size) - 1
	for filled := uint(0); filled <= all; filled++ {
		other := all ^ filled
		if bits.OnesCount(filled) != size/2 ||
			filled&(filled>>1)&(filled>>2) != 0 || other&(other>>1)&(other>>2) != 0 {
			continue
		}
		var pattern [maxSize]domain
		for i := 0; i < size; i++ {
			pattern[i] = hollow
			if filled&(1<<i) != 0 {
				pattern[i] = solid
			}
		}
		patterns = append(patterns, pattern)
	}
	return patterns
}

// lineSupport computes the symbols that appear in at least one legal pattern
// compatible with a row or column's remaining candidates.
func (b *board) lineSupport(start, step int) [maxSize]domain {
	var support [maxSize]domain
patternLoop:
	for _, pattern := range b.patterns {
		for j, symbol := range pattern[:b.size] {
			if symbol&b.cells[start+j*step] == 0 {
				continue patternLoop
			}
		}
		for j, symbol := range pattern[:b.size] {
			support[j] |= symbol
		}
	}
	return support
}

func (b *board) propagate() bool {
	for {
		changed := false
		for i := 0; i < b.size; i++ {
			if !b.pruneLine(i*b.size, 1, &changed) || !b.pruneLine(i, b.size, &changed) {
				return false
			}
		}
		for _, clue := range b.clues {
			first := b.cells[clue.first] & clue.partner(b.cells[clue.second])
			second := b.cells[clue.second] & clue.partner(b.cells[clue.first])
			if first == 0 || second == 0 {
				return false
			}
			b.restrict(clue.first, first, &changed)
			b.restrict(clue.second, second, &changed)
		}
		if !changed {
			return true
		}
	}
}

func (b *board) pruneLine(start, step int, changed *bool) bool {
	support := b.lineSupport(start, step)
	if support[0] == 0 {
		return false
	}
	for offset, d := range support[:b.size] {
		b.restrict(start+offset*step, d, changed)
	}
	return true
}

func (b *board) restrict(index int, allowed domain, changed *bool) {
	if previous := b.cells[index]; previous != allowed {
		b.cells[index] = allowed
		*changed = true
	}
}

func (b *board) firstOpen() int {
	for i, cell := range b.cells[:b.size*b.size] {
		if cell == either {
			return i
		}
	}
	return -1
}

func (b board) search(limit int, answer *board, rng *rand.Rand) int {
	if !b.propagate() {
		return 0
	}
	i := b.firstOpen()
	if i < 0 {
		if answer != nil {
			*answer = b
		}
		return 1
	}

	choices := [2]domain{hollow, solid}
	if rng != nil && rng.IntN(2) == 1 {
		choices[0], choices[1] = choices[1], choices[0]
	}
	count := 0
	for _, choice := range choices {
		b.cells[i] = choice
		count += b.search(limit-count, answer, rng)
		if count == limit {
			break
		}
	}
	return count
}

func (b *board) writeValues(grid *gridy.Grid) {
	for i, d := range b.cells[:len(grid.Cells)] {
		switch d {
		case hollow:
			grid.Cells[i].Value = Hollow
		case solid:
			grid.Cells[i].Value = Solid
		case either:
			grid.Cells[i].Value = Empty
		}
	}
}
