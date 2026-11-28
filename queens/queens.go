// Package queens implements the regional Queens logic puzzle.
package queens

import (
	"errors"
	"fmt"

	"github.com/cohesian-tools/gridy"
)

const (
	Name           = "queens"
	GeneratedSize  = 7
	RegionBoundary = "region"
	minSize        = 4
	maxSize        = 9
)

var (
	ErrRegion     = errors.New("invalid Queens regions")
	ErrConflict   = errors.New("conflicting Queens placements")
	ErrUnsolvable = errors.New("Queens has no solution")
	ErrSolution   = errors.New("invalid Queens solution")
	ErrGeneration = errors.New("Queens generation exhausted its attempts")
)

type Game struct{}

var _ gridy.Game = Game{}

func (Game) Symbol(value gridy.Value) (rune, error) {
	switch value {
	case 0:
		return 0, nil
	case 1:
		return '♛', nil
	default:
		return 0, fmt.Errorf("%w: Queens value %d", gridy.ErrValue, value)
	}
}

// Validate checks the region layout and placed queens. A valid partial
// placement can still be unsolvable.
func (Game) Validate(grid gridy.Grid) error {
	_, err := readBoard(grid)
	return err
}

// CheckSolution verifies completeness and preservation of regions, placements,
// and given flags from the problem.
func (Game) CheckSolution(problem, solution gridy.Grid) error {
	start, err := readBoard(problem)
	if err != nil {
		return fmt.Errorf("problem: %w", err)
	}
	end, err := readBoard(solution)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSolution, err)
	}
	if start.size != end.size || start.regions != end.regions {
		return fmt.Errorf("%w: region layout changed", ErrSolution)
	}
	for row := 0; row < start.size; row++ {
		if end.placed[row] == 0 {
			return fmt.Errorf("%w: row %d is empty", ErrSolution, row)
		}
		if start.placed[row] != 0 && start.placed[row] != end.placed[row] {
			return fmt.Errorf("%w: moved a queen in row %d", ErrSolution, row)
		}
	}
	for i, cell := range problem.Cells {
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
	if size != grid.Cols || size < minSize || size > maxSize {
		return board{}, fmt.Errorf("%w: Queens requires a square from %d×%d to %d×%d", gridy.ErrShape, minSize, minSize, maxSize, maxSize)
	}

	b := board{size: size}
	var columns, regions mask
	for i, cell := range grid.Cells {
		row, col := i/size, i%size
		if cell.RegionID == nil || *cell.RegionID < 0 || *cell.RegionID >= size {
			return board{}, fmt.Errorf("%w: cell (%d, %d) requires a region ID in [0, %d)", ErrRegion, row, col, size)
		}
		region := *cell.RegionID
		b.regions[i] = region

		switch {
		case cell.Value == 0 && !cell.Given:
			continue
		case cell.Value != 1:
			return board{}, fmt.Errorf("%w: Queens cell (%d, %d) has value %d with given=%t", gridy.ErrValue, row, col, cell.Value, cell.Given)
		}
		column, area := mask(1)<<col, mask(1)<<region
		if b.placed[row] != 0 || columns&column != 0 || regions&area != 0 ||
			(row > 0 && nextTo(b.placed[row-1])&column != 0) {
			return board{}, fmt.Errorf("%w: queen at (%d, %d)", ErrConflict, row, col)
		}
		b.placed[row] = column
		columns |= column
		regions |= area
	}
	if err := b.checkRegions(); err != nil {
		return board{}, err
	}
	return b, nil
}

func (b board) checkRegions() error {
	var visited [maxSize * maxSize]bool
	var regions mask
	for i, region := range b.regions[:b.size*b.size] {
		if visited[i] {
			continue
		}
		bit := mask(1) << region
		if regions&bit != 0 {
			return fmt.Errorf("%w: region %d is disconnected", ErrRegion, region)
		}
		regions |= bit

		visited[i] = true
		queue := []int{i}
		for head := 0; head < len(queue); head++ {
			for _, next := range neighbors(b.size, queue[head]) {
				if next >= 0 && !visited[next] && b.regions[next] == region {
					visited[next] = true
					queue = append(queue, next)
				}
			}
		}
	}
	if regions != all(b.size) {
		return fmt.Errorf("%w: expected %d nonempty regions", ErrRegion, b.size)
	}
	return nil
}

func neighbors(size, i int) [4]int {
	row, col := i/size, i%size
	out := [4]int{-1, -1, -1, -1}
	if row > 0 {
		out[0] = i - size
	}
	if row+1 < size {
		out[1] = i + size
	}
	if col > 0 {
		out[2] = i - 1
	}
	if col+1 < size {
		out[3] = i + 1
	}
	return out
}
