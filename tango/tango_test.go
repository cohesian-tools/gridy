package tango

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/cohesian-tools/gridy"
)

func emptyGrid(t *testing.T, size int) gridy.Grid {
	t.Helper()
	grid, err := gridy.New(size, size)
	if err != nil {
		t.Fatal(err)
	}
	return grid
}

func edge(row, col int, orientation gridy.EdgeOrientation, relation gridy.EdgeRelation) gridy.Edge {
	return gridy.Edge{
		EdgeKey:  gridy.EdgeKey{Row: row, Col: col, Orientation: orientation},
		Relation: relation,
	}
}

func setValues(grid *gridy.Grid, digits string) {
	for i, digit := range digits {
		switch digit {
		case '+':
			grid.Cells[i].Value = Solid
		case '-':
			grid.Cells[i].Value = Hollow
		}
	}
}

func TestValidate(t *testing.T) {
	game := Game{}
	tests := []struct {
		name   string
		change func(*gridy.Grid)
		want   error
	}{
		{"rectangle", func(g *gridy.Grid) {
			g.Rows = 4
			g.Cols = 9
		}, gridy.ErrShape},
		{"odd square", func(g *gridy.Grid) {
			g.Rows, g.Cols, g.Cells = 5, 5, g.Cells[:25]
		}, gridy.ErrShape},
		{"invalid symbol value", func(g *gridy.Grid) { g.Cells[0].Value = 2 }, gridy.ErrValue},
		{"empty given", func(g *gridy.Grid) { g.Cells[0].Given = true }, gridy.ErrValue},
		{"horizontal triple", func(g *gridy.Grid) { setValues(g, "+++") }, ErrConflict},
		{"vertical triple", func(g *gridy.Grid) { setValues(g, "-.....-.....-") }, ErrConflict},
		{"unbalanced row", func(g *gridy.Grid) { setValues(g, "++.++.") }, ErrConflict},
		{"unbalanced column", func(g *gridy.Grid) {
			for _, row := range []int{0, 1, 3, 4} {
				g.Cells[row*g.Cols].Value = Solid
			}
		}, ErrConflict},
		{"exterior horizontal clue", func(g *gridy.Grid) {
			g.Edges = []gridy.Edge{edge(0, 0, gridy.Horizontal, gridy.Equal)}
		}, ErrClue},
		{"exterior vertical clue", func(g *gridy.Grid) {
			g.Edges = []gridy.Edge{edge(0, g.Cols, gridy.Vertical, gridy.Unequal)}
		}, ErrClue},
		{"mismatched horizontal clue", func(g *gridy.Grid) {
			g.Edges = []gridy.Edge{edge(1, 0, gridy.Horizontal, gridy.Equal)}
			setValues(g, "+.....-")
		}, ErrConflict},
		{"mismatched vertical clue", func(g *gridy.Grid) {
			g.Edges = []gridy.Edge{edge(0, 1, gridy.Vertical, gridy.Unequal)}
			setValues(g, "++")
		}, ErrConflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			grid := emptyGrid(t, 6)
			tc.change(&grid)
			if err := game.Validate(grid); !errors.Is(err, tc.want) {
				t.Fatalf("Validate got %v, want %v", err, tc.want)
			}
			if _, err := game.Solve(grid); !errors.Is(err, tc.want) {
				t.Fatalf("Solve got %v, want %v", err, tc.want)
			}
		})
	}

	// Repeated rows are valid. A styled perimeter can exist without a clue.
	valid := emptyGrid(t, 4)
	setValues(&valid, "++----++++----++")
	valid.Edges = []gridy.Edge{
		edge(0, 0, gridy.Horizontal, ""),
		edge(0, 1, gridy.Vertical, gridy.Equal),
		edge(1, 0, gridy.Horizontal, gridy.Unequal),
	}
	if err := game.Validate(valid); err != nil {
		t.Fatal(err)
	}
	if err := game.CheckSolution(valid, valid.Clone()); err != nil {
		t.Fatal(err)
	}
}

func TestSolveAndCount(t *testing.T) {
	game := Game{}
	ambiguous := emptyGrid(t, 4)
	if count, err := game.CountSolutions(ambiguous); err != nil || count != 2 {
		t.Fatalf("ambiguous puzzle got (%d, %v), want 2", count, err)
	}
	first, err := game.Solve(ambiguous)
	if err != nil {
		t.Fatal(err)
	}
	again, err := game.Solve(ambiguous)
	if err != nil || !reflect.DeepEqual(first, again) {
		t.Fatalf("ambiguous solve was not deterministic: %v", err)
	}
	if err := game.CheckSolution(ambiguous, first); err != nil {
		t.Fatal(err)
	}

	// All four clues allow both symbols in isolation. The cycle is impossible.
	impossible := emptyGrid(t, 4)
	impossible.Edges = []gridy.Edge{
		edge(0, 1, gridy.Vertical, gridy.Equal), edge(1, 1, gridy.Vertical, gridy.Equal),
		edge(1, 0, gridy.Horizontal, gridy.Equal), edge(1, 1, gridy.Horizontal, gridy.Unequal),
	}
	if err := game.Validate(impossible); err != nil {
		t.Fatalf("expected locally valid puzzle: %v", err)
	}
	if count, err := game.CountSolutions(impossible); err != nil || count != 0 {
		t.Fatalf("impossible puzzle got (%d, %v), want 0", count, err)
	}
	if _, err := game.Solve(impossible); !errors.Is(err, ErrUnsolvable) {
		t.Fatalf("impossible puzzle: %v", err)
	}

	problem := emptyGrid(t, 8)
	answer, err := game.Solve(problem)
	if err != nil {
		t.Fatal(err)
	}
	if err := game.CheckSolution(problem, answer); err != nil {
		t.Fatal(err)
	}
}

func TestSolutionPreservesProblem(t *testing.T) {
	game := Game{}
	problem := emptyGrid(t, 4)
	setValues(&problem, "+.----++++----++")
	color := "#123"
	problem.Cells[0].Given = true
	problem.Cells[1].Style = &gridy.CellStyle{Fill: &color}
	problem.Edges = []gridy.Edge{
		edge(0, 1, gridy.Vertical, gridy.Equal),
		edge(1, 0, gridy.Horizontal, gridy.Unequal),
	}
	before := problem.Clone()
	answer, err := game.Solve(problem)
	if err != nil {
		t.Fatal(err)
	}
	if count, err := game.CountSolutions(problem); err != nil || count != 1 {
		t.Fatalf("expected one solution, got (%d, %v)", count, err)
	}
	slices.Reverse(answer.Edges)
	if err := game.CheckSolution(problem, answer); err != nil {
		t.Fatalf("reordering clues changed their meaning: %v", err)
	}
	if answer.Cells[1].Style == nil || *answer.Cells[1].Style.Fill != color {
		t.Fatal("solution dropped cell style")
	}
	*answer.Cells[1].Style.Fill = ""
	answer.Edges[0].Relation = ""
	if !reflect.DeepEqual(problem, before) {
		t.Fatal("Solve modified or aliased the problem")
	}
	if err := game.CheckSolution(problem, answer); !errors.Is(err, ErrSolution) {
		t.Fatalf("changed clue: %v", err)
	}
	if err := game.CheckSolution(problem, problem); !errors.Is(err, ErrSolution) {
		t.Fatalf("incomplete solution: %v", err)
	}
}

func TestGenerate(t *testing.T) {
	game := Game{}
	var previous gridy.Grid
	for _, seed := range []int64{42, 0, math.MinInt64, math.MaxInt64} {
		options := gridy.GenerateOptions{Level: gridy.Easy, Seed: seed}
		puzzle, err := game.Generate(options)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		again, err := game.Generate(options)
		if err != nil || !reflect.DeepEqual(puzzle, again) {
			t.Fatalf("seed %d was not reproducible: %v", seed, err)
		}
		problem := puzzle.Problem
		if puzzle.Game != Name || puzzle.Level != gridy.Easy || puzzle.Seed == nil || *puzzle.Seed != seed ||
			problem.Rows != GeneratedSize || problem.Cols != GeneratedSize || puzzle.Solution == nil {
			t.Fatalf("seed %d: incorrect metadata", seed)
		}
		if reflect.DeepEqual(previous, problem) {
			t.Fatalf("seed %d repeated the previous puzzle", seed)
		}
		previous = problem
		if err := game.CheckSolution(problem, *puzzle.Solution); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if count, err := game.CountSolutions(problem); err != nil || count != 1 {
			t.Fatalf("seed %d: CountSolutions got (%d, %v)", seed, count, err)
		}
		b, err := readBoard(problem)
		if err != nil || !b.propagate() || b.firstOpen() != -1 {
			t.Fatalf("seed %d: easy puzzle required search: %v", seed, err)
		}
		givens := 0
		for _, cell := range problem.Cells {
			if cell.Given != (cell.Value != Empty) {
				t.Fatalf("seed %d: nonzero value and given disagree", seed)
			}
			if cell.Given {
				givens++
			}
		}
		relations := map[gridy.EdgeRelation]int{}
		for _, edge := range problem.Edges {
			relations[edge.Relation]++
		}
		if givens != easyGivens || len(problem.Edges) != 2*cluesPerKind ||
			relations[gridy.Equal] != cluesPerKind || relations[gridy.Unequal] != cluesPerKind {
			t.Fatalf("seed %d: got %d givens and %v clues", seed, givens, relations)
		}
	}
	if _, err := game.Generate(gridy.GenerateOptions{Level: "unknown"}); !errors.Is(err, gridy.ErrLevel) {
		t.Errorf("unknown level: %v", err)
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
		if err != nil || solvesByPropagation(b) || !solvesByProbes(b) {
			t.Fatalf("seed %d must need a single-cell contradiction probe: %v", seed, err)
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
			solved, _, probes := b.deduce(2)
			if !solved || probes < 1 || (probes == 1) != (level == gridy.Hard) {
				t.Fatalf("want one nested probe for hard or several for expert, got %d (solved: %v)", probes, solved)
			}
		})
	}
}
