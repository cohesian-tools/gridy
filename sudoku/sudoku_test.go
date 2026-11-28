package sudoku

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/cohesian-tools/gridy"
)

const knownPuzzle = "530070000" +
	"600195000" +
	"098000060" +
	"800060003" +
	"400803001" +
	"700020006" +
	"060000280" +
	"000419005" +
	"000080079"

const knownAnswer = "534678912" +
	"672195348" +
	"198342567" +
	"859761423" +
	"426853791" +
	"713924856" +
	"961537284" +
	"287419635" +
	"345286179"

func fixture(t *testing.T, digits string) gridy.Grid {
	t.Helper()
	grid, err := gridy.New(Size, Size)
	if err != nil {
		t.Fatal(err)
	}
	if len(digits) != len(grid.Cells) {
		t.Fatalf("fixture has %d digits", len(digits))
	}
	for i := range digits {
		digit := gridy.Value(digits[i] - '0')
		grid.Cells[i] = gridy.Cell{Value: digit, Given: digit != 0}
	}
	return grid
}

func TestValidate(t *testing.T) {
	game := Game{}
	if err := game.Validate(fixture(t, knownPuzzle)); err != nil {
		t.Fatalf("valid partial grid: %v", err)
	}
	if err := game.Validate(fixture(t, knownAnswer)); err != nil {
		t.Fatalf("valid complete grid: %v", err)
	}
	tests := []struct {
		name   string
		change func(*gridy.Grid)
		want   error
	}{
		{"wrong shape", func(g *gridy.Grid) { g.Rows = 3 }, gridy.ErrShape},
		{"negative value", func(g *gridy.Grid) { g.Cells[0].Value = -1 }, gridy.ErrValue},
		{"digit too large", func(g *gridy.Grid) { g.Cells[0].Value = 10 }, gridy.ErrValue},
		{"blank given", func(g *gridy.Grid) { g.Cells[2].Given = true }, gridy.ErrValue},
		{"row conflict", func(g *gridy.Grid) { g.Cells[8].Value = 3 }, ErrConflict},
		{"column conflict", func(g *gridy.Grid) { g.Cells[6*Size].Value = 5 }, ErrConflict},
		{"box conflict", func(g *gridy.Grid) { g.Cells[2*Size+1].Value = 5 }, ErrConflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			grid := fixture(t, knownPuzzle)
			tc.change(&grid)
			if err := game.Validate(grid); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if _, err := game.Solve(grid); !errors.Is(err, tc.want) {
				t.Fatalf("Solve got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestSolveAndCount(t *testing.T) {
	game := Game{}
	problem := fixture(t, knownPuzzle)
	fill := "#231"
	problem.Cells[2].Style = &gridy.CellStyle{Fill: &fill}
	before := problem.Clone()
	answer, err := game.Solve(problem)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(problem, before) {
		t.Fatal("Solve modified input")
	}
	if err := game.CheckSolution(problem, answer); err != nil {
		t.Fatal(err)
	}
	for i, cell := range answer.Cells {
		if cell.Value != gridy.Value(knownAnswer[i]-'0') {
			t.Errorf("cell %d got %d, want %c", i, cell.Value, knownAnswer[i])
		}
	}
	if answer.Cells[2].Style == nil || *answer.Cells[2].Style.Fill != fill {
		t.Fatal("Solve dropped cell style")
	}
	*answer.Cells[2].Style.Fill = ""
	if fill == "" {
		t.Fatal("solution shares cell style with problem")
	}

	wrongClue := fixture(t, knownAnswer)
	for i := range wrongClue.Cells {
		wrongClue.Cells[i].Given = problem.Cells[i].Given
		switch wrongClue.Cells[i].Value {
		case 4:
			wrongClue.Cells[i].Value = 5
		case 5:
			wrongClue.Cells[i].Value = 4
		}
	}
	if err := game.CheckSolution(problem, wrongClue); !errors.Is(err, ErrSolution) {
		t.Fatalf("solution changed a clue: %v", err)
	}
	if err := game.CheckSolution(problem, problem); !errors.Is(err, ErrSolution) {
		t.Fatalf("partial solution: %v", err)
	}

	impossible := problem.Clone()
	impossible.Cells[2].Value = 1
	if err := game.Validate(impossible); err != nil {
		t.Fatalf("expected locally valid unsatisfiable grid: %v", err)
	}
	if _, err := game.Solve(impossible); !errors.Is(err, ErrUnsolvable) {
		t.Fatalf("unsatisfiable solve: %v", err)
	}
	ambiguous, err := gridy.New(Size, Size)
	if err != nil {
		t.Fatal(err)
	}
	oneAnswer, err := game.Solve(ambiguous)
	if err != nil {
		t.Fatal(err)
	}
	again, err := game.Solve(ambiguous)
	if err != nil || !reflect.DeepEqual(oneAnswer, again) {
		t.Fatalf("ambiguous solve was not deterministic: %v", err)
	}
	if err := game.CheckSolution(ambiguous, oneAnswer); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		grid gridy.Grid
		want int
	}{{impossible, 0}, {problem, 1}, {ambiguous, 2}} {
		got, err := game.CountSolutions(tc.grid)
		if err != nil || got != tc.want {
			t.Errorf("CountSolutions got (%d, %v), want %d", got, err, tc.want)
		}
	}
}

func TestGenerate(t *testing.T) {
	game := Game{}
	for _, seed := range []int64{0, 42, math.MinInt64, math.MaxInt64} {
		options := gridy.GenerateOptions{Level: gridy.Easy, Seed: seed}
		puzzle, err := game.Generate(options)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		again, err := game.Generate(options)
		if err != nil || !reflect.DeepEqual(puzzle, again) {
			t.Fatalf("seed %d was not reproducible: %v", seed, err)
		}
		if puzzle.Game != Name || puzzle.Level != gridy.Easy || puzzle.Seed == nil ||
			*puzzle.Seed != seed || puzzle.Solution == nil {
			t.Fatalf("seed %d metadata: %+v", seed, puzzle)
		}
		problem, solution := puzzle.Problem, *puzzle.Solution
		if err := game.CheckSolution(problem, solution); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if count, err := game.CountSolutions(problem); err != nil || count != 1 {
			t.Fatalf("seed %d CountSolutions got (%d, %v)", seed, count, err)
		}
		board, err := readBoard(problem)
		if err != nil || !solvesBySingles(board) {
			t.Fatalf("seed %d could not be solved by singles: %v", seed, err)
		}
		givens := 0
		for _, cell := range problem.Cells {
			if cell.Given != (cell.Value != 0) {
				t.Fatalf("nonzero and given disagree: %+v", cell)
			}
			if cell.Given {
				givens++
			}
		}
		if givens != easyClues || len(problem.Edges) != 36 || len(solution.Edges) != 36 {
			t.Fatalf("seed %d: got %d givens and %d edges", seed, givens, len(problem.Edges))
		}
		solution.Cells[0].Value = -1
		solution.Edges[0].Boundary = ""
		if problem.Cells[0].Value == -1 || problem.Edges[0].Boundary != BoxBoundary {
			t.Fatal("generated solution shares mutable state with its problem")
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
		if err != nil || solvesBySingles(b) || !solvesWithSingles(b, true) {
			t.Fatalf("seed %d must need hidden singles and solve with singles: %v", seed, err)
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
			solved, probes := b.deduceWithProbes()
			if !solved || probes < 1 || (probes == 1) != (level == gridy.Hard) {
				t.Fatalf("want one forced placement for hard or several for expert, got %d (solved: %v)", probes, solved)
			}
		})
	}
}
