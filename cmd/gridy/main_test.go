package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/cohesian-tools/gridy"
	"github.com/cohesian-tools/gridy/sudoku"
)

func invoke(args []string, input []byte) (int, []byte, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, bytes.NewReader(input), &stdout, &stderr)
	return code, stdout.Bytes(), stderr.String()
}

func requireRun(t *testing.T, args []string, input []byte) []byte {
	t.Helper()
	code, output, diagnostic := invoke(args, input)
	if code != 0 || diagnostic != "" {
		t.Fatalf("gridy %v exited %d: %s", args, code, diagnostic)
	}
	return output
}

func TestCLIWorkflow(t *testing.T) {
	game := sudoku.Game{}
	args := []string{"generate", "--game", "sudoku", "--level", "easy", "--seed", "42"}
	document := requireRun(t, args, nil)
	if again := requireRun(t, args, nil); !bytes.Equal(document, again) {
		t.Fatal("same seed produced different CLI output")
	}
	puzzle, err := gridy.DecodePuzzle(bytes.NewReader(document), game.Symbol)
	if err != nil {
		t.Fatal(err)
	}
	if puzzle.Seed == nil || *puzzle.Seed != 42 || len(puzzle.Problem.Cells) != 81 ||
		puzzle.Solution == nil || len(puzzle.Solution.Cells) != 81 {
		t.Fatalf("unexpected generated puzzle: %+v", puzzle)
	}
	if err := game.CheckSolution(puzzle.Problem, *puzzle.Solution); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "puzzle.json")
	if err := os.WriteFile(path, document, 0o600); err != nil {
		t.Fatal(err)
	}
	status := requireRun(t, []string{"validate", "--input", path}, nil)
	var validity map[string]bool
	if err := json.Unmarshal(status, &validity); err != nil || !validity["valid"] || !validity["unique"] {
		t.Fatalf("validate produced %s, parse error %v", status, err)
	}

	supplied := puzzle.Solution
	puzzle.Solution = nil
	var problem bytes.Buffer
	if err := gridy.EncodePuzzle(&problem, puzzle, game.Symbol); err != nil {
		t.Fatal(err)
	}
	solved := requireRun(t, []string{"solve", "--input", "-"}, problem.Bytes())
	answer, err := gridy.DecodePuzzle(bytes.NewReader(solved), game.Symbol)
	if err != nil || !reflect.DeepEqual(answer.Problem, puzzle.Problem) || !reflect.DeepEqual(answer.Solution, supplied) {
		t.Fatalf("solve did not preserve problem and reproduce answer: %v", err)
	}
	requireRun(t, []string{"validate", "--input", "-"}, solved)

	zero := requireRun(t, []string{"generate", "--seed", "0"}, nil)
	if p, err := gridy.DecodePuzzle(bytes.NewReader(zero), game.Symbol); err != nil || p.Seed == nil || *p.Seed != 0 {
		t.Fatalf("explicit zero seed was not preserved: %v", err)
	}
	generated := requireRun(t, []string{"generate"}, nil)
	p, err := gridy.DecodePuzzle(bytes.NewReader(generated), game.Symbol)
	if err != nil || p.Seed == nil {
		t.Fatalf("generated seed was not recorded: %v", err)
	}
	if replay := requireRun(t, []string{"generate", "--seed", seedString(t, generated)}, nil); !bytes.Equal(generated, replay) {
		t.Fatal("omitted seed could not be replayed")
	}
}

func seedString(t *testing.T, document []byte) string {
	t.Helper()
	var header struct {
		Seed string `json:"seed"`
	}
	if err := json.Unmarshal(document, &header); err != nil {
		t.Fatal(err)
	}
	return header.Seed
}

func TestCLIInputFailures(t *testing.T) {
	game := sudoku.Game{}
	problem, err := gridy.New(sudoku.Size, sudoku.Size)
	if err != nil {
		t.Fatal(err)
	}
	digits := "531070000600195000098000060800060003400803001700020006060000280000419005000080079"
	for i := range digits {
		problem.Cells[i].Value = gridy.Value(digits[i] - '0')
	}
	puzzle := gridy.Puzzle{Game: sudoku.Name, Problem: problem}
	var unsatisfiable bytes.Buffer
	if err := gridy.EncodePuzzle(&unsatisfiable, puzzle, game.Symbol); err != nil {
		t.Fatal(err)
	}

	puzzle.Problem.Cells[2].Value = 3
	var contradictory bytes.Buffer
	if err := gridy.EncodePuzzle(&contradictory, puzzle, game.Symbol); err != nil {
		t.Fatal(err)
	}

	puzzle.Problem, err = gridy.New(sudoku.Size, sudoku.Size)
	if err != nil {
		t.Fatal(err)
	}
	var ambiguous bytes.Buffer
	if err := gridy.EncodePuzzle(&ambiguous, puzzle, game.Symbol); err != nil {
		t.Fatal(err)
	}
	if status := requireRun(t, []string{"validate"}, ambiguous.Bytes()); string(status) != "{\"valid\":true,\"unique\":false}\n" {
		t.Fatalf("ambiguous validity: %s", status)
	}

	tests := []struct {
		args  []string
		input []byte
		want  string
	}{
		{[]string{"generate", "--game", "unknown"}, nil, "unsupported game"},
		{[]string{"generate", "--level", "hard"}, nil, "unsupported difficulty"},
		{[]string{"generate", "--level", "novice"}, nil, "unknown difficulty"},
		{[]string{"generate", "--seed", "x"}, nil, "invalid value"},
		{[]string{"generate", "--seed", "9223372036854775808"}, nil, "value out of range"},
		{[]string{"generate", "extra"}, nil, "unexpected argument"},
		{[]string{"solve"}, []byte("garbage"), "decode puzzle"},
		{[]string{"solve"}, unsatisfiable.Bytes(), "no solution"},
		{[]string{"validate"}, unsatisfiable.Bytes(), "no solution"},
		{[]string{"validate"}, contradictory.Bytes(), "conflicting Sudoku digits"},
	}
	for _, tc := range tests {
		code, output, diagnostic := invoke(tc.args, tc.input)
		if code == 0 || len(output) != 0 || !strings.Contains(diagnostic, tc.want) {
			t.Errorf("%v exited %d, stdout %q, stderr %q; wanted %q", tc.args, code, output, diagnostic, tc.want)
		}
	}
}

func TestCLIHelp(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"generate", "--help"}, {"solve", "--help"}, {"validate", "--help"}} {
		if help := requireRun(t, args, nil); !bytes.Contains(help, []byte("gridy")) {
			t.Errorf("%v did not print usage: %q", args, help)
		}
	}
}

func TestExecutableArgumentFromLauncher(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), filepath.Base(exe))
	if err := os.WriteFile(other, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{[]string{"gridy"}, nil},
		{[]string{"gridy", "--help"}, []string{"--help"}},
		{[]string{"gridy", exe, "--help"}, []string{"--help"}},
		{[]string{"gridy", exe, "generate", "--seed", "42"}, []string{"generate", "--seed", "42"}},
		{[]string{"gridy", other, "--help"}, []string{other, "--help"}},
		{[]string{"gridy", "solve", "--input", exe}, []string{"solve", "--input", exe}},
	} {
		if args := commandArgs(tc.args); !reflect.DeepEqual(args, tc.want) {
			t.Errorf("commandArgs(%q) = %q, want %q", tc.args, args, tc.want)
		}
	}
	requireRun(t, commandArgs([]string{"gridy", exe, "--help"}), nil)
}

func TestExampleMatchesSeed(t *testing.T) {
	example, err := os.ReadFile(filepath.Join("..", "..", "examples", "sudoku.json"))
	if err != nil {
		t.Fatal(err)
	}
	generated := requireRun(t, []string{"generate", "--seed", "42"}, nil)
	if !bytes.Equal(example, generated) {
		t.Fatal("example differs from seed 42 generation")
	}
}

func TestCLIMedium(t *testing.T) {
	for _, game := range []string{"sudoku", "queens", "tango"} {
		t.Run(game, func(t *testing.T) {
			generated := requireRun(t, []string{"generate", "--game", game, "--level", "medium", "--seed", "42"}, nil)
			var document map[string]json.RawMessage
			if err := json.Unmarshal(generated, &document); err != nil {
				t.Fatal(err)
			}
			if string(document["level"]) != `"medium"` || len(document["solution"]) == 0 {
				t.Fatalf("invalid medium puzzle for %s", game)
			}
			delete(document, "solution")
			problem, err := json.Marshal(document)
			if err != nil {
				t.Fatal(err)
			}
			status := requireRun(t, []string{"validate", "--game", game}, problem)
			if string(status) != "{\"valid\":true,\"unique\":true}\n" {
				t.Fatalf("expected a unique medium puzzle, got %s", status)
			}
			solved := requireRun(t, []string{"solve", "--game", game}, problem)
			if !bytes.Equal(solved, generated) {
				t.Fatal("solving the problem did not reproduce the generated solution")
			}
		})
	}
}
