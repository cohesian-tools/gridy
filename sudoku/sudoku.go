// Package sudoku implements standard 9×9 Sudoku.
package sudoku

import (
	"errors"
	"fmt"

	"github.com/cohesian-tools/gridy"
)

const (
	Name        = "sudoku"
	Size        = 9
	boxSize     = 3
	cellCount   = Size * Size
	BoxBoundary = "box"
)

var (
	ErrConflict   = errors.New("conflicting Sudoku digits")
	ErrUnsolvable = errors.New("Sudoku has no solution")
	ErrSolution   = errors.New("invalid Sudoku solution")
	ErrGeneration = errors.New("Sudoku generation exhausted its attempts")
)

type Game struct{}

var _ gridy.Game = Game{}

func (Game) Symbol(value gridy.Value) (rune, error) {
	if value == 0 {
		return 0, nil
	}
	if value < 1 || value > Size {
		return 0, fmt.Errorf("%w: Sudoku digit %d", gridy.ErrValue, value)
	}
	return '0' + rune(value), nil
}

// Validate accepts complete or partial, conflict-free Sudoku grids. It
// does not establish whether a partial grid can be completed.
func (Game) Validate(grid gridy.Grid) error {
	_, err := readBoard(grid)
	return err
}

// CheckSolution validates both grids and verifies completeness and clue
// preservation. Use CountSolutions to check uniqueness independently.
func (game Game) CheckSolution(problem, solution gridy.Grid) error {
	if err := game.Validate(problem); err != nil {
		return fmt.Errorf("problem: %w", err)
	}
	if err := game.Validate(solution); err != nil {
		return fmt.Errorf("%w: %w", ErrSolution, err)
	}
	for i, cell := range solution.Cells {
		row, col := i/Size, i%Size
		clue := problem.Cells[i]
		switch {
		case cell.Value == 0:
			return fmt.Errorf("%w: empty cell (%d, %d)", ErrSolution, row, col)
		case clue.Value != 0 && cell.Value != clue.Value:
			return fmt.Errorf("%w: changed clue at (%d, %d)", ErrSolution, row, col)
		case cell.Given != clue.Given:
			return fmt.Errorf("%w: changed given flag at (%d, %d)", ErrSolution, row, col)
		}
	}
	return nil
}

func readBoard(grid gridy.Grid) (board, error) {
	if err := grid.Validate(); err != nil {
		return board{}, err
	}
	if grid.Rows != Size || grid.Cols != Size {
		return board{}, fmt.Errorf("%w: Sudoku requires %d×%d", gridy.ErrShape, Size, Size)
	}
	var result board
	for i, cell := range grid.Cells {
		row, col := i/Size, i%Size
		if cell.Value == 0 && !cell.Given {
			continue
		}
		if cell.Value < 1 || cell.Value > Size {
			return board{}, fmt.Errorf("%w: Sudoku cell (%d, %d) has value %d with given=%t", gridy.ErrValue, row, col, cell.Value, cell.Given)
		}
		bit := mask(1) << uint(cell.Value-1)
		if result.candidates(i)&bit == 0 {
			return board{}, fmt.Errorf("%w: digit %d at (%d, %d)", ErrConflict, cell.Value, row, col)
		}
		result.place(i, bit)
	}
	return result, nil
}
