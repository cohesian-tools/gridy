package gridy

import (
	"errors"
	"fmt"
)

// Level is a public difficulty label interpreted by each game.
type Level string

const (
	Easy   Level = "easy"
	Medium Level = "medium"
	Hard   Level = "hard"
	Expert Level = "expert"
)

var (
	ErrLevel            = errors.New("unknown difficulty level")
	ErrUnsupportedLevel = errors.New("unsupported difficulty level")
)

func (l Level) Validate() error {
	switch l {
	case Easy, Medium, Hard, Expert:
		return nil
	default:
		return fmt.Errorf("%w: %q", ErrLevel, l)
	}
}

type GenerateOptions struct {
	Level Level
	Seed  int64
}

// Puzzle associates a problem with optional generation metadata and a solution.
// A nil Seed denotes an unknown seed. Zero is a valid explicit seed.
type Puzzle struct {
	Game     string
	Level    Level
	Seed     *int64
	Problem  Grid
	Solution *Grid
}

// SymbolMapper returns one Unicode rune per value. A zero rune marks the
// absence of a display symbol.
type SymbolMapper func(Value) (rune, error)

// Game defines the behavior of a grid puzzle. Validate checks a partial or
// complete grid against the game's local rules.
type Game interface {
	Generate(GenerateOptions) (Puzzle, error)
	Solve(Grid) (Grid, error)
	Validate(Grid) error
	Symbol(Value) (rune, error)
}
