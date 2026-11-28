package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cohesian-tools/gridy"
	"github.com/cohesian-tools/gridy/queens"
)

func TestQueensCLIWorkflow(t *testing.T) {
	document := requireRun(t, []string{"generate", "--game", "queens", "--seed", "42"}, nil)
	example, err := os.ReadFile(filepath.Join("..", "..", "examples", "queens.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(document, example) {
		t.Fatal("example differs from seed 42 generation")
	}

	game := queens.Game{}
	puzzle, err := gridy.DecodePuzzle(bytes.NewReader(document), game.Symbol)
	if err != nil {
		t.Fatal(err)
	}
	if puzzle.Game != queens.Name || puzzle.Solution == nil || !bytes.Contains(document, []byte("♛")) {
		t.Fatalf("expected a Queens problem and Unicode solution symbols")
	}
	if status := requireRun(t, []string{"validate", "--game", "queens"}, document); string(status) != "{\"valid\":true,\"unique\":true}\n" {
		t.Fatalf("validate produced %s", status)
	}

	puzzle.Solution = nil
	var problem bytes.Buffer
	if err := gridy.EncodePuzzle(&problem, puzzle, game.Symbol); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "queens.json")
	if err := os.WriteFile(path, problem.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	solved := requireRun(t, []string{"solve", "--game", "queens", "--input", path}, nil)
	if !bytes.Equal(solved, document) {
		t.Fatal("solving the problem did not reproduce the paired document")
	}

	tests := []struct {
		args  []string
		input []byte
		want  string
	}{
		{[]string{"validate", "--game", "sudoku"}, problem.Bytes(), `input game "queens" does not match "sudoku"`},
		{[]string{"generate", "--game", "queens", "--level", "hard"}, nil, "unsupported difficulty"},
		{[]string{"validate", "--game", "queens"}, bytes.Replace(document, []byte("♛"), []byte("1"), 1), "does not match value"},
	}
	for _, tc := range tests {
		code, output, diagnostic := invoke(tc.args, tc.input)
		if code == 0 || len(output) != 0 || !strings.Contains(diagnostic, tc.want) {
			t.Errorf("%v exited %d, stdout %q, stderr %q; wanted %q", tc.args, code, output, diagnostic, tc.want)
		}
	}
}
