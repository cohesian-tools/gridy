# Gridy JSON v1

The seed-42 [Sudoku](../examples/sudoku.json), [Queens](../examples/queens.json),
and [Tango](../examples/tango.json) are complete, playable examples.
The CLI uses one envelope for generated and manually supplied puzzles.

## Envelope

| Field | Type | Meaning |
| --- | --- | --- |
| `schemaVersion` | integer | Required. The current version is `1`. |
| `game` | string | Required. The Go CLI accepts `"sudoku"`, `"queens"`, and `"tango"`. |
| `level` | string | Optional. One of `easy`, `medium`, `hard`, or `expert`. The engine's generation support is game-specific. |
| `seed` | string | Optional signed int64 in decimal, for example `"42"` or `"-9223372036854775808"`. A string keeps all 64 bits across JavaScript JSON parsing. |
| `problem` | grid | Required. The input to solve or validate. |
| `solution` | grid | Optional. A completed grid associated with the problem. Generated documents include it. |

To create a problem-only document, omit the `solution` field. Omit level and
seed when that metadata is unavailable. Import expects one JSON document and
rejects unknown fields and unsupported schema versions. The reusable Go codec
validates the grid geometry and value-to-symbol mapping. The game validates
rules, solvability, and any supplied solution.

## Grid and cells

A grid has positive integer `rows` and `cols`, and exactly `rows * cols` objects
in `cells`. Cells are stored in row-major order, at index `row * cols + col`.
Sudoku uses 9 rows, 9 columns, and 81 cells.

| Cell field | Type | Meaning |
| --- | --- | --- |
| `value` | integer | Required authoritative value in the Go int8 range. See the game encodings below. |
| `symbol` | string | Required. One Unicode code point for display, or `""` when there is no symbol. Import verifies it against the numeric value. |
| `given` | boolean | Marks an original clue or placement. Defaults to false when omitted. Givens must be nonzero for all three games. |
| `regionId` | integer | Optional game-defined region. Explicit zero is preserved. Queens requires this field on every cell. |
| `style` | cell style | Optional visual attributes. |

All three games treat every nonzero problem value as fixed during solving.
Solutions preserve those values and all `given` flags. Filled cells retain
their original false flag. The solver copies topology and visual attributes
from the problem into its output.

| Game | Numeric values | Display symbols |
| --- | --- | --- |
| Sudoku | `0` blank, `1` through `9` digits | `""`, `"1"` through `"9"` |
| Queens | `0` empty, `1` queen | `""`, `"♛"` |
| Tango | `0` blank, `-1` hollow, `1` solid | `""`, `"○"`, `"●"` |

Queens accepts square boards from 4×4 through 9×9. On an N×N board, assign
each cell a `regionId` from 0 through N−1. Each ID must appear and form one
orthogonally connected region. Solutions preserve the ID at every cell.
Generated puzzles are 7×7 and start with all cells empty.

Tango accepts 4×4, 6×6, and 8×8 boards. A completed line contains half of each
symbol and never three matching symbols in consecutive cells. Generation uses
6×6 boards.

## Edges and nodes

Coordinates are zero-based. Each cell `(r,c)` has top `H(r,c)`, right
`V(r,c+1)`, bottom `H(r+1,c)`, and left `V(r,c)` sides. The right side of
`(0,0)` and the left side of `(0,1)` share the same edge, `V(0,1)`.

| Primitive | Coordinate bounds | Geometry |
| --- | --- | --- |
| `horizontal` edge `(r,c)` | `0 ≤ r ≤ rows`, `0 ≤ c < cols` | Node `(r,c)` to `(r,c+1)` |
| `vertical` edge `(r,c)` | `0 ≤ r < rows`, `0 ≤ c ≤ cols` | Node `(r,c)` to `(r+1,c)` |
| Intersection node `(r,c)` | `0 ≤ r ≤ rows`, `0 ≤ c ≤ cols` | A grid-line crossing, including corners |

The geometry is implicit. The optional `edges` array holds overrides keyed by
`row`, `col`, and `orientation`. Each record can carry an optional `style`,
game-defined `boundary` role, or `relation` of `equal` or `unequal`.
The optional `nodes` array holds overrides keyed by `row` and `col`, with
optional `style`. Duplicate canonical keys and out-of-bounds coordinates are
invalid. Each override explicitly supplies its key. A generated Sudoku emits
36 internal edge segments with `"boundary":"box"`, spanning lines 3 and 6 in both
orientations. Exterior edges and intersections can be drawn from the grid
dimensions.

A generated Queens puzzle emits a `"boundary":"region"` edge for each shared
segment between cells with different region IDs. The `regionId` field is the
source of truth for regions. A renderer can derive these boundaries from IDs
when a hand-authored puzzle omits the edges.

In Tango, a `relation` of `"equal"` or `"unequal"` is a clue for the two cells
touching that edge. Such clues must be on internal edges. An unmarked edge
carries no clue. For example, the following clue requires different symbols in
cells `(0,0)` and `(0,1)`.

```json
{"row":0,"col":1,"orientation":"vertical","relation":"unequal"}
```

## Styles and rendering

| Scope | Optional fields |
| --- | --- |
| Grid `style` | `background` (color string), `cell` (cell defaults), `edge` (edge defaults), `node` (node defaults) |
| Cell style | `fill`, `symbolColor` (color strings) |
| Edge style | `stroke` (color string), `width` (number), `dash` (number array), `visible` (boolean) |
| Node style | `fill`, `stroke` (color strings), `radius` (number), `visible` (boolean) |

Omitted or null optional visual fields are unset. `0`, `false`, `""`, and `[]`
are explicit and survive round trips. Zero width or false visibility can
suppress an ordinary edge. An empty dash array requests a solid stroke.
Lengths must be finite and nonnegative. Colors, geometry units, typography, and
cell sizing are resolved by the renderer.

Game semantic constraints take precedence. For each property, use the first
value supplied by the primitive style, the grid default for that primitive, the
theme, and the renderer default, in that order. Keep Sudoku box boundaries
visible, clues distinguishable, and Queens regions visually distinct. Put each
Tango relationship marker on the shared edge it describes. Draw the
grid background, cell fills, shared edges, nodes, then symbols and annotations.
Draw each canonical edge once and use the exported `symbol` string for the
cell glyph.
