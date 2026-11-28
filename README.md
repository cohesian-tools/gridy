# Gridy

Gridy is a Go library and CLI for generating, solving, validating, and exporting
grid puzzles. It supports standard 9×9 Sudoku, regional Queens, and Tango.
The module uses the Go standard library and requires Go 1.22 or later.

## CLI

From this checkout, install with `go install ./cmd/gridy` or build a local binary
with `go build ./cmd/gridy`. The same commands work in Termux with Go installed.

```sh
gridy generate --game sudoku --level easy --seed 42 > puzzle.json
gridy validate --input puzzle.json
gridy solve --input - < puzzle.json > solved.json

gridy generate --game queens --seed 42 > queens.json
gridy validate --game queens --input queens.json
gridy solve --game queens --input - < queens.json > queens-solved.json

gridy generate --game tango --seed 42 > tango.json
gridy validate --game tango --input tango.json
gridy solve --game tango --input - < tango.json > tango-solved.json
```

The game defaults to `sudoku` and the generation level defaults to `easy`.
Pass `--game queens` or `--game tango` when working with those puzzles.
Use `--level easy`, `medium`, `hard`, or `expert` with any of the three games.
If you omit `--seed`, Gridy chooses and records a signed 64-bit seed. Use the
recorded value to replay generation. An explicit `--seed 0` is reproducible.

`generate` and `solve` write a [Gridy JSON v1 puzzle](docs/json-v1.md) to stdout.
`solve` and `validate` read that same envelope, with an optional solution, from
a file or from stdin when `--input` is omitted or set to `-`. If a solution is
supplied, both commands verify it against the problem. `solve` computes its
answer independently and preserves the problem and its metadata. `validate`
writes a status such as `{"valid":true,"unique":true}`. For a solvable puzzle with
several answers it writes `"unique":false`. Invalid or unsatisfiable input exits
nonzero with diagnostics on stderr. Use `gridy --help` or a command's `--help`
for usage and examples.

## Go API

`github.com/cohesian-tools/gridy` defines the concrete `Grid`, the `Game`
interface, the paired `Puzzle` type, and `EncodePuzzle` / `DecodePuzzle`.
The `sudoku`, `queens`, and `tango` subpackages each provide a `Game{}`
implementation of `gridy.Game`. They can be used directly from Go.

```go
game := sudoku.Game{}
puzzle, err := game.Generate(gridy.GenerateOptions{Level: gridy.Easy, Seed: 42})
if err != nil {
    return err
}
return gridy.EncodePuzzle(w, puzzle, game.Symbol)
```

- `Grid.Validate` checks dimensions, row-major cell count, canonical topology,
  and geometric style values. `Grid.At` and `Grid.Set` copy cell metadata.
  `Grid.Clone` deep-copies cells, edges, nodes, and styles. Ordinary Go
  assignment shares slices and pointers.
- `Game.Generate` returns the problem, solution, and generation metadata together.
  `Game.Symbol` maps game values to Unicode runes. A zero rune means the value
  has no display symbol. The JSON codec takes this mapping explicitly.
- `sudoku.Game.Validate` accepts conflict-free partial and complete grids.
  `Solve` returns a detached completion or an error. It chooses the lowest
  candidate first in the first row-major cell with the fewest candidates, which
  gives ambiguous puzzles a deterministic answer. `CheckSolution` verifies
  completeness, clue values, and given flags. `CountSolutions` stops at two.
- `queens.Game.Validate` checks the region layout and placed queens.
  `Solve` preserves grid metadata and chooses the first completion in
  row/column order if there are several. `CheckSolution` verifies completeness,
  region layout, placements, and given flags. `CountSolutions` stops at two.
- `tango.Game.Validate` checks the row and column rules and compatibility of
  each edge clue with the cells beside it. `Solve` preserves grid metadata and
  tries a hollow circle first when deduction leaves a choice.
  `CheckSolution` verifies completeness, original placements, given flags,
  and edge clues. `CountSolutions` stops at two.

## Difficulty and generation

All three games support the four difficulty levels. Gridy verifies that the
generated problem has one solution and rates it with deterministic deductions.
For `hard`, the deduction pass stalls at the medium rules once and needs a
stronger step to continue. For `expert`, it needs that stronger step at least
twice. These ratings describe Gridy's deduction order. Unknown labels return
`gridy.ErrLevel`. Generation returns an error if its attempt limit is reached.

### Sudoku

An easy Sudoku has 40 clues and can be solved by repeatedly filling a cell
with one possible digit. A medium Sudoku has 32 clues and needs at least one
hidden single, where a digit has only one possible cell within a row, column,
or box. Hard uses 27 clues and expert uses 25. At those levels, Gridy tests
the candidate digits by applying singles after each assumption. When every
other candidate leads to a contradiction, the surviving digit is forced.
Solve and validate work on any standard Sudoku input.

Generation uses a local PCG seeded with the supplied int64 and randomized
backtracking to fill a board. It tries clue removals in a shuffled order, keeping
a removal only when the solution count is one. The generator allows up to 32
attempts for easy, 256 for medium, and 1,024 each for hard and expert.
Seeded output is reproducible for the same engine version and options.

### Queens

Place one queen in each row, column, and region. Queens may share a long
diagonal, provided they do not touch at a corner. Regions are orthogonally
connected. The solver accepts square boards from 4×4 through 9×9.

The generator builds 7×7 puzzles with no preplaced queens. It starts with a
legal placement and grows one connected region from each position. It keeps
layouts with a unique solution. On easy, repeatedly placing a queen in the
only available cell of a row, column, or region completes the puzzle. Medium
also requires eliminating cells that conflict with every possible queen
placement in a row, column, or region. At hard and expert, Gridy tentatively
places a queen and applies the medium rules until it can reject that cell
through a contradiction. Generation uses a seeded local PCG and allows up to
1,024 layout attempts for easy and medium, and 65,536 for hard and expert.

### Tango

Fill each row and column with equal numbers of hollow (`○`) and solid (`●`)
circles. Three matching symbols in consecutive cells are forbidden in either
direction. An `equal` clue requires the two cells it separates to match. An
`unequal` clue requires different symbols. The solver accepts 4×4, 6×6, and
8×8 boards.

The seeded generator builds 6×6 puzzles with four equal and four unequal
clues. Easy uses six given cells and solves by repeatedly narrowing row and
column patterns and applying edge clues. Medium uses four given cells and
needs one or more contradiction probes. A probe tests a symbol in one cell
with the usual deductions. A contradiction proves the other symbol. Hard and
expert use two given cells and require nested probes. Gridy tests an assumption
using the full medium deductions, including their own probes, to prove a
contradiction. The attempt limits are 64 for easy, 256 for medium, and 2,048
for hard and expert.

## Development

The root package keeps concrete grid data, typed visual properties, and the JSON
codec together. Each game package owns its constraints, generation, and
solving. Cells use a flat slice of signed `int8` values with game-defined
meaning, and the grid stores sparse attributes for shared edges and
intersections. The CLI dispatches to a game, handles I/O, and formats results.

The versioned format includes numeric values, game-derived display symbols,
semantic box and region boundaries, edge relationships, and typed visual overrides. See the
[contract](docs/json-v1.md) for topology and the renderer's style precedence.

```sh
gofmt -l .
go test ./...
go vet ./...
go build ./cmd/gridy
go run ./cmd/gridy generate --seed 42 > examples/sudoku.json
go run ./cmd/gridy validate --input examples/sudoku.json
go run ./cmd/gridy generate --game queens --seed 42 > examples/queens.json
go run ./cmd/gridy validate --game queens --input examples/queens.json
go run ./cmd/gridy generate --game tango --seed 42 > examples/tango.json
go run ./cmd/gridy validate --game tango --input examples/tango.json
```

The seed-42 examples for [Sudoku](examples/sudoku.json),
[Queens](examples/queens.json), and [Tango](examples/tango.json) include their
solutions. CLI tests compare each example byte-for-byte against seeded
generation.
