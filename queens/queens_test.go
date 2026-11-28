package queens

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/cohesian-tools/gridy"
)

func rowRegions(t *testing.T, size int) gridy.Grid {
	t.Helper()
	grid, err := gridy.New(size, size)
	if err != nil {
		t.Fatal(err)
	}
	for i := range grid.Cells {
		region := i / size
		grid.Cells[i].RegionID = &region
	}
	return grid
}

func TestValidateRules(t *testing.T) {
	game := Game{}
	tests := []struct {
		name   string
		change func(*gridy.Grid)
		want   error
	}{
		{"shape", func(g *gridy.Grid) { g.Rows = 2; g.Cols = 8 }, gridy.ErrShape},
		{"missing region ID", func(g *gridy.Grid) { g.Cells[0].RegionID = nil }, ErrRegion},
		{"out of range region ID", func(g *gridy.Grid) { *g.Cells[0].RegionID = 4 }, ErrRegion},
		{"empty region", func(g *gridy.Grid) {
			for i := 12; i < 16; i++ {
				*g.Cells[i].RegionID = 2
			}
		}, ErrRegion},
		{"disconnected region", func(g *gridy.Grid) { *g.Cells[0].RegionID = 2 }, ErrRegion},
		{"invalid value", func(g *gridy.Grid) { g.Cells[0].Value = 2 }, gridy.ErrValue},
		{"empty given", func(g *gridy.Grid) { g.Cells[0].Given = true }, gridy.ErrValue},
		{"same row", func(g *gridy.Grid) {
			for i := range g.Cells {
				*g.Cells[i].RegionID = i % g.Cols
			}
			g.Cells[0].Value, g.Cells[3].Value = 1, 1
		}, ErrConflict},
		{"same column", func(g *gridy.Grid) { g.Cells[0].Value, g.Cells[8].Value = 1, 1 }, ErrConflict},
		{"same region", func(g *gridy.Grid) {
			for _, i := range []int{4, 8, 9} {
				*g.Cells[i].RegionID = 0
			}
			g.Cells[0].Value, g.Cells[9].Value = 1, 1
		}, ErrConflict},
		{"touching corners", func(g *gridy.Grid) { g.Cells[0].Value, g.Cells[5].Value = 1, 1 }, ErrConflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			grid := rowRegions(t, 4)
			tc.change(&grid)
			if err := game.Validate(grid); !errors.Is(err, tc.want) {
				t.Fatalf("Validate got %v, want %v", err, tc.want)
			}
			if _, err := game.Solve(grid); !errors.Is(err, tc.want) {
				t.Fatalf("Solve got %v, want %v", err, tc.want)
			}
		})
	}

	// Queens at (0,1) and (3,4) share a long diagonal.
	base := rowRegions(t, 5)
	answer := base.Clone()
	for row, col := range []int{1, 3, 0, 4, 2} {
		answer.Cells[row*answer.Cols+col].Value = 1
	}
	if err := game.CheckSolution(base, answer); err != nil {
		t.Fatalf("legal long diagonal: %v", err)
	}
}

func TestSolveAndCount(t *testing.T) {
	game := Game{}
	problem := rowRegions(t, 4)
	color := "#eee"
	problem.Cells[1].Style = &gridy.CellStyle{Fill: &color}
	if count, err := game.CountSolutions(problem); err != nil || count != 2 {
		t.Fatalf("ambiguous puzzle got (%d, %v), want 2", count, err)
	}
	first, err := game.Solve(problem)
	if err != nil {
		t.Fatal(err)
	}
	second, err := game.Solve(problem)
	if err != nil || !reflect.DeepEqual(first, second) {
		t.Fatalf("ambiguous solve was not deterministic: %v", err)
	}
	if err := game.CheckSolution(problem, first); err != nil {
		t.Fatal(err)
	}

	impossible := problem.Clone()
	impossible.Cells[0].Value = 1
	if err := game.Validate(impossible); err != nil {
		t.Fatalf("expected locally valid placement: %v", err)
	}
	if count, err := game.CountSolutions(impossible); err != nil || count != 0 {
		t.Fatalf("impossible puzzle got (%d, %v), want 0", count, err)
	}
	if _, err := game.Solve(impossible); !errors.Is(err, ErrUnsolvable) {
		t.Fatalf("impossible puzzle: %v", err)
	}

	problem.Cells[1].Value = 1
	problem.Cells[1].Given = true
	if count, err := game.CountSolutions(problem); err != nil || count != 1 {
		t.Fatalf("puzzle with one given got (%d, %v), want 1", count, err)
	}
	before := problem.Clone()
	answer, err := game.Solve(problem)
	if err != nil {
		t.Fatal(err)
	}
	if err := game.CheckSolution(problem, answer); err != nil {
		t.Fatal(err)
	}
	if answer.Cells[1].Style == nil || *answer.Cells[1].Style.Fill != color {
		t.Fatal("answer lost style metadata")
	}
	*answer.Cells[1].Style.Fill = ""
	if !reflect.DeepEqual(problem, before) {
		t.Fatal("Solve modified or aliased the problem")
	}

	changed := answer.Clone()
	changed.Cells[1].Given = false
	if err := game.CheckSolution(problem, changed); !errors.Is(err, ErrSolution) {
		t.Fatalf("changed given flag: %v", err)
	}
	changed = answer.Clone()
	*changed.Cells[3].RegionID = 1
	if err := game.Validate(changed); err != nil {
		t.Fatalf("expected valid changed region layout: %v", err)
	}
	if err := game.CheckSolution(problem, changed); !errors.Is(err, ErrSolution) {
		t.Fatalf("changed layout: %v", err)
	}
	if err := game.CheckSolution(problem, problem); !errors.Is(err, ErrSolution) {
		t.Fatalf("incomplete solution: %v", err)
	}
}

func TestGenerate(t *testing.T) {
	game := Game{}
	var previous gridy.Grid
	for _, seed := range []int64{42, 0, math.MinInt64, math.MaxInt64} {
		opts := gridy.GenerateOptions{Level: gridy.Easy, Seed: seed}
		puzzle, err := game.Generate(opts)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		again, err := game.Generate(opts)
		if err != nil || !reflect.DeepEqual(puzzle, again) {
			t.Fatalf("seed %d was not reproducible: %v", seed, err)
		}
		problem := puzzle.Problem
		if puzzle.Game != Name || puzzle.Level != gridy.Easy || puzzle.Seed == nil || *puzzle.Seed != seed ||
			problem.Rows != GeneratedSize || problem.Cols != GeneratedSize || puzzle.Solution == nil {
			t.Fatalf("seed %d: incorrect puzzle metadata", seed)
		}
		if reflect.DeepEqual(previous, problem) {
			t.Fatalf("seed %d repeated the preceding region layout", seed)
		}
		previous = problem
		if err := game.CheckSolution(problem, *puzzle.Solution); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if count, err := game.CountSolutions(problem); err != nil || count != 1 {
			t.Fatalf("seed %d: CountSolutions got (%d, %v)", seed, count, err)
		}
		board, err := readBoard(problem)
		if err != nil || !solvesBySingles(board) {
			t.Fatalf("seed %d: easy puzzle cannot be solved by singles: %v", seed, err)
		}
		checkRegionEdges(t, problem)
		for _, cell := range problem.Cells {
			if cell.Value != 0 || cell.Given {
				t.Fatalf("seed %d: generated problem preplaced a queen", seed)
			}
		}
		*puzzle.Solution.Cells[0].RegionID = -1
		if *problem.Cells[0].RegionID == -1 {
			t.Fatal("generated solution shares region IDs with problem")
		}
	}
	if _, err := game.Generate(gridy.GenerateOptions{Level: "unknown"}); !errors.Is(err, gridy.ErrLevel) {
		t.Errorf("unknown level: %v", err)
	}
}

func checkRegionEdges(t *testing.T, problem gridy.Grid) {
	t.Helper()
	expected := make(map[gridy.EdgeKey]bool)
	for row := 0; row < problem.Rows; row++ {
		for col := 0; col < problem.Cols; col++ {
			i := row*problem.Cols + col
			region := *problem.Cells[i].RegionID
			if row+1 < problem.Rows && *problem.Cells[i+problem.Cols].RegionID != region {
				expected[gridy.EdgeKey{Row: row + 1, Col: col, Orientation: gridy.Horizontal}] = true
			}
			if col+1 < problem.Cols && *problem.Cells[i+1].RegionID != region {
				expected[gridy.EdgeKey{Row: row, Col: col + 1, Orientation: gridy.Vertical}] = true
			}
		}
	}
	for _, edge := range problem.Edges {
		if !expected[edge.EdgeKey] || edge.Boundary != RegionBoundary {
			t.Fatalf("unexpected region edge: %+v", edge)
		}
		delete(expected, edge.EdgeKey)
	}
	if len(expected) != 0 {
		t.Fatalf("missing region edges: %v", expected)
	}
}

func TestGenerateMedium(t *testing.T) {
	game := Game{}
	for _, seed := range []int64{0, 42, math.MinInt64, math.MaxInt64} {
		opts := gridy.GenerateOptions{Level: gridy.Medium, Seed: seed}
		puzzle, err := game.Generate(opts)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		again, err := game.Generate(opts)
		if err != nil || !reflect.DeepEqual(puzzle, again) {
			t.Fatalf("seed %d was not reproducible: %v", seed, err)
		}
		b, err := readBoard(puzzle.Problem)
		if err != nil || solvesBySingles(b) || !solvesWithElimination(b, true) {
			t.Fatalf("seed %d must need elimination and solve without search: %v", seed, err)
		}
		if count, err := game.CountSolutions(puzzle.Problem); err != nil || count != 1 {
			t.Fatalf("seed %d: CountSolutions got (%d, %v)", seed, count, err)
		}
	}
}

func TestAdvancedDifficulty(t *testing.T) {
	game := Game{}
	for _, level := range []gridy.Level{gridy.Hard, gridy.Expert} {
		t.Run(string(level), func(t *testing.T) {
			puzzle, err := game.Generate(gridy.GenerateOptions{Level: level, Seed: 42})
			if err != nil {
				t.Fatal(err)
			}
			b, err := readBoard(puzzle.Problem)
			if err != nil {
				t.Fatal(err)
			}
			checkRegionEdges(t, puzzle.Problem)
			rules := newDeductionRules(b)
			solved, probes := rules.deduceWithProbes(newDeductionState())
			if !solved || probes < 1 || (probes == 1) != (level == gridy.Hard) {
				t.Fatalf("want one rejected placement for hard or several for expert, got %d (solved: %v)", probes, solved)
			}
		})
	}
}
