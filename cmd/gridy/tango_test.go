package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cohesian-tools/gridy"
	"github.com/cohesian-tools/gridy/tango"
)

func TestTangoCLIWorkflow(t *testing.T) {
	puzzleJSON := requireRun(t, []string{"generate", "--game", "tango", "--seed", "42"}, nil)
	example, err := os.ReadFile(filepath.Join("..", "..", "examples", "tango.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(puzzleJSON, example) {
		t.Fatal("example differs from seed 42 generation")
	}
	game := tango.Game{}
	puzzle, err := gridy.DecodePuzzle(bytes.NewReader(puzzleJSON), game.Symbol)
	if err != nil {
		t.Fatal(err)
	}
	if puzzle.Game != tango.Name || puzzle.Solution == nil ||
		!bytes.Contains(puzzleJSON, []byte("○")) || !bytes.Contains(puzzleJSON, []byte("●")) {
		t.Fatal("expected a Tango problem and both solution symbols")
	}
	puzzle.Solution = nil
	var problem bytes.Buffer
	if err := gridy.EncodePuzzle(&problem, puzzle, game.Symbol); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "tango.json")
	if err := os.WriteFile(path, problem.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	status := requireRun(t, []string{"validate", "--game", "tango", "--input", path}, nil)
	if string(status) != "{\"valid\":true,\"unique\":true}\n" {
		t.Fatalf("validate produced %s", status)
	}
	solved := requireRun(t, []string{"solve", "--game", "tango", "--input", "-"}, problem.Bytes())
	if !bytes.Equal(solved, puzzleJSON) {
		t.Fatal("solving the problem did not reproduce the paired document")
	}

	for _, tc := range []struct {
		args  []string
		input []byte
		want  string
	}{
		{[]string{"generate", "--game", "tango", "--level", "expert"}, nil, "unsupported difficulty"},
		{[]string{"validate", "--game", "tango"}, bytes.Replace(puzzleJSON, []byte("○"), []byte("●"), 1), "does not match value"},
	} {
		code, output, diagnostic := invoke(tc.args, tc.input)
		if code == 0 || len(output) != 0 || !strings.Contains(diagnostic, tc.want) {
			t.Errorf("%v exited %d, stdout %q, stderr %q; wanted %q", tc.args, code, output, diagnostic, tc.want)
		}
	}
}
