// Package tango implements Gridy's two-symbol balance puzzle.
package tango

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/cohesian-tools/gridy"
)

const (
	Name          = "tango"
	GeneratedSize = 6
	minSize       = 4
	maxSize       = 8

	Empty  gridy.Value = 0
	Hollow gridy.Value = -1
	Solid  gridy.Value = 1
)

var (
	ErrClue       = errors.New("invalid Tango edge clue")
	ErrConflict   = errors.New("conflicting Tango values")
	ErrUnsolvable = errors.New("Tango has no solution")
	ErrSolution   = errors.New("invalid Tango solution")
	ErrGeneration = errors.New("Tango generation exhausted its attempts")
)

type Game struct{}

var _ gridy.Game = Game{}

func (Game) Symbol(value gridy.Value) (rune, error) {
	switch value {
	case Empty:
		return 0, nil
	case Hollow:
		return '○', nil
	case Solid:
		return '●', nil
	default:
		return 0, fmt.Errorf("%w: Tango value %d", gridy.ErrValue, value)
	}
}

// Validate checks that the supplied values are consistent with each row,
// column, and clue in isolation. It does not establish solvability.
func (Game) Validate(grid gridy.Grid) error {
	_, err := readBoard(grid)
	return err
}

// CheckSolution verifies completeness and preservation of the original
// placements, given flags, and edge clues.
func (Game) CheckSolution(problem, solution gridy.Grid) error {
	start, err := readBoard(problem)
	if err != nil {
		return fmt.Errorf("problem: %w", err)
	}
	end, err := readBoard(solution)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSolution, err)
	}
	if start.size != end.size {
		return fmt.Errorf("%w: board size changed", ErrSolution)
	}
	if !slices.Equal(start.clues, end.clues) {
		return fmt.Errorf("%w: edge clues changed", ErrSolution)
	}
	for i, cell := range problem.Cells {
		if end.cells[i] == either {
			return fmt.Errorf("%w: empty cell (%d, %d)", ErrSolution, i/start.size, i%start.size)
		}
		if start.cells[i]&end.cells[i] == 0 {
			return fmt.Errorf("%w: changed placement at (%d, %d)", ErrSolution, i/start.size, i%start.size)
		}
		if cell.Given != solution.Cells[i].Given {
			return fmt.Errorf("%w: changed given flag at (%d, %d)", ErrSolution, i/start.size, i%start.size)
		}
	}
	return nil
}

func readBoard(grid gridy.Grid) (board, error) {
	if err := grid.Validate(); err != nil {
		return board{}, err
	}
	size := grid.Rows
	if size != grid.Cols || size < minSize || size > maxSize || size%2 != 0 {
		return board{}, fmt.Errorf("%w: Tango requires a square of size 4, 6, or 8", gridy.ErrShape)
	}

	b := newBoard(size)
	for i, cell := range grid.Cells {
		switch {
		case cell.Value == Empty && !cell.Given:
			continue
		case cell.Value == Hollow:
			b.cells[i] = hollow
		case cell.Value == Solid:
			b.cells[i] = solid
		default:
			return board{}, fmt.Errorf("%w: Tango cell (%d, %d) has value %d with given=%t", gridy.ErrValue, i/size, i%size, cell.Value, cell.Given)
		}
	}

	for _, edge := range grid.Edges {
		if edge.Relation == "" {
			continue
		}
		position, ok := readClue(edge, size)
		if !ok {
			return board{}, fmt.Errorf("%w: %s edge (%d, %d) is on the perimeter", ErrClue, edge.Orientation, edge.Row, edge.Col)
		}
		if b.cells[position.first]&position.partner(b.cells[position.second]) == 0 {
			return board{}, fmt.Errorf("%w: %s edge (%d, %d)", ErrConflict, edge.Orientation, edge.Row, edge.Col)
		}
		b.clues = append(b.clues, position)
	}
	slices.SortFunc(b.clues, func(a, b clue) int {
		if first := cmp.Compare(a.first, b.first); first != 0 {
			return first
		}
		return cmp.Compare(a.second, b.second)
	})

	for index := 0; index < size; index++ {
		if b.lineSupport(index*size, 1)[0] == 0 {
			return board{}, fmt.Errorf("%w: row %d cannot be completed", ErrConflict, index)
		}
		if b.lineSupport(index, size)[0] == 0 {
			return board{}, fmt.Errorf("%w: column %d cannot be completed", ErrConflict, index)
		}
	}
	return b, nil
}

type clue struct {
	first, second int
	relation      gridy.EdgeRelation
}

func readClue(edge gridy.Edge, size int) (clue, bool) {
	second := edge.Row*size + edge.Col
	switch edge.Orientation {
	case gridy.Horizontal:
		return clue{first: second - size, second: second, relation: edge.Relation},
			edge.Row > 0 && edge.Row < size
	case gridy.Vertical:
		return clue{first: second - 1, second: second, relation: edge.Relation},
			edge.Col > 0 && edge.Col < size
	default:
		return clue{}, false
	}
}

func (c clue) partner(d domain) domain {
	if c.relation == gridy.Unequal {
		return (d&hollow)<<1 | (d&solid)>>1
	}
	return d
}

func (c clue) edge(size int) gridy.Edge {
	key := gridy.EdgeKey{
		Row: c.second / size, Col: c.second % size, Orientation: gridy.Vertical,
	}
	if c.second-c.first == size {
		key.Orientation = gridy.Horizontal
	}
	return gridy.Edge{EdgeKey: key, Relation: c.relation}
}
