package main

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/cohesian-tools/gridy"
	"github.com/cohesian-tools/gridy/queens"
	"github.com/cohesian-tools/gridy/sudoku"
	"github.com/cohesian-tools/gridy/tango"
)

const usage = `Gridy generates, solves, and validates Sudoku, Queens, and Tango puzzles.

Usage:
  gridy generate --game sudoku --level easy --seed 42
  gridy generate --game queens --level easy --seed 42
  gridy generate --game tango --level easy --seed 42
  gridy solve --game tango --input tango.json
  gridy validate --game sudoku --input -

Each command accepts --help. Puzzle input and output use Gridy JSON v1.
`

type commandGame interface {
	gridy.Game
	CheckSolution(problem, solution gridy.Grid) error
	CountSolutions(gridy.Grid) (int, error)
}

func main() {
	os.Exit(run(commandArgs(os.Args), os.Stdin, os.Stdout, os.Stderr))
}

func commandArgs(argv []string) []string {
	if len(argv) < 2 {
		return nil
	}
	args := argv[1:]
	if !filepath.IsAbs(args[0]) {
		return args
	}

	// Some Termux launchers insert the binary's absolute path before the
	// user's arguments. The Android linker can obscure os.Executable.
	executable, _ := os.Executable()
	if sameFile(args[0], executable) {
		return args[1:]
	}
	if runtime.GOOS == "android" {
		self := os.Getenv("TERMUX_EXEC__PROC_SELF_EXE")
		if filepath.IsAbs(self) && sameFile(args[0], self) {
			return args[1:]
		}
		if invoked, err := exec.LookPath(argv[0]); err == nil && sameFile(args[0], invoked) {
			return args[1:]
		}
	}
	return args
}

func sameFile(a, b string) bool {
	if a == b {
		return true
	}
	left, err := os.Stat(a)
	if err != nil {
		return false
	}
	right, err := os.Stat(b)
	return err == nil && os.SameFile(left, right)
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}

	command := args[0]
	switch command {
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return 0
	case "generate", "solve", "validate":
	default:
		fmt.Fprintf(stderr, "gridy: unknown command %q\n", command)
		return 2
	}

	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	gameName := flags.String("game", sudoku.Name, "game (sudoku, queens, or tango)")
	var level *string
	var seed *int64
	var input *string
	if command == "generate" {
		level = flags.String("level", string(gridy.Easy), "difficulty (easy, medium, hard, or expert)")
		flags.Func("seed", "signed 64-bit seed (optional)", func(value string) error {
			parsed, err := strconv.ParseInt(value, 10, 64)
			if err == nil {
				seed = &parsed
			}
			return err
		})
	} else {
		input = flags.String("input", "-", "path to a puzzle envelope or - for stdin")
	}

	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printCommandHelp(stdout, flags)
			return 0
		}
		fmt.Fprintf(stderr, "gridy: %v\n", err)
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "gridy: unexpected argument %q\n", flags.Arg(0))
		return 2
	}
	var game commandGame
	switch *gameName {
	case sudoku.Name:
		game = sudoku.Game{}
	case queens.Name:
		game = queens.Game{}
	case tango.Name:
		game = tango.Game{}
	default:
		fmt.Fprintf(stderr, "gridy: unsupported game %q\n", *gameName)
		return 2
	}

	var err error
	if command == "generate" {
		err = generate(stdout, game, gridy.Level(*level), seed)
	} else {
		err = readAndRun(command, *input, stdin, stdout, *gameName, game)
	}
	if err != nil {
		fmt.Fprintf(stderr, "gridy: %v\n", err)
		return 1
	}
	return 0
}

func printCommandHelp(w io.Writer, flags *flag.FlagSet) {
	command := flags.Name()
	fmt.Fprintf(w, "Usage: gridy %s [options]\n", command)
	flags.SetOutput(w)
	flags.PrintDefaults()
	switch command {
	case "generate":
		fmt.Fprintln(w, "Example: gridy generate --level easy --seed 42")
	case "solve":
		fmt.Fprintln(w, "Example: gridy solve --input puzzle.json")
	case "validate":
		fmt.Fprintln(w, "Example: gridy validate --input - < puzzle.json")
	}
}

func generate(dst io.Writer, game gridy.Game, level gridy.Level, seed *int64) error {
	if seed == nil {
		var random [8]byte
		if _, err := rand.Read(random[:]); err != nil {
			return fmt.Errorf("choose seed: %w", err)
		}
		value := int64(binary.LittleEndian.Uint64(random[:]))
		seed = &value
	}
	puzzle, err := game.Generate(gridy.GenerateOptions{Level: level, Seed: *seed})
	if err != nil {
		return err
	}
	return gridy.EncodePuzzle(dst, puzzle, game.Symbol)
}

func readAndRun(command, path string, stdin io.Reader, stdout io.Writer, gameName string, game commandGame) error {
	input := stdin
	if path != "-" {
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		input = file
	}

	puzzle, err := gridy.DecodePuzzle(input, game.Symbol)
	if err != nil {
		return err
	}
	if puzzle.Game != gameName {
		return fmt.Errorf("input game %q does not match %q", puzzle.Game, gameName)
	}
	if puzzle.Solution != nil {
		if err := game.CheckSolution(puzzle.Problem, *puzzle.Solution); err != nil {
			return err
		}
	}

	if command == "solve" {
		solution, err := game.Solve(puzzle.Problem)
		if err != nil {
			return err
		}
		puzzle.Solution = &solution
		return gridy.EncodePuzzle(stdout, puzzle, game.Symbol)
	}

	count, err := game.CountSolutions(puzzle.Problem)
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("puzzle has no solution")
	}
	return json.NewEncoder(stdout).Encode(struct {
		Valid  bool `json:"valid"`
		Unique bool `json:"unique"`
	}{Valid: true, Unique: count == 1})
}
