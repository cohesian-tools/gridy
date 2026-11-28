package gridy

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"unicode/utf8"
)

const SchemaVersion = 1

type wirePuzzle struct {
	SchemaVersion int       `json:"schemaVersion"`
	Game          string    `json:"game"`
	Level         Level     `json:"level,omitempty"`
	Seed          *string   `json:"seed,omitempty"`
	Problem       *wireGrid `json:"problem"`
	Solution      *wireGrid `json:"solution,omitempty"`
}

type wireGrid struct {
	Rows  int        `json:"rows"`
	Cols  int        `json:"cols"`
	Cells []wireCell `json:"cells"`
	Style *GridStyle `json:"style,omitempty"`
	Edges []wireEdge `json:"edges,omitempty"`
	Nodes []wireNode `json:"nodes,omitempty"`
}

type wirePosition struct {
	Row *int `json:"row"`
	Col *int `json:"col"`
}

type wireEdge struct {
	wirePosition
	Orientation EdgeOrientation `json:"orientation"`
	Boundary    string          `json:"boundary,omitempty"`
	Relation    EdgeRelation    `json:"relation,omitempty"`
	Style       *EdgeStyle      `json:"style,omitempty"`
}

type wireNode struct {
	wirePosition
	Style *NodeStyle `json:"style,omitempty"`
}

type wireCell struct {
	Value    *Value     `json:"value"`
	Symbol   *string    `json:"symbol"`
	Given    bool       `json:"given"`
	RegionID *int       `json:"regionId,omitempty"`
	Style    *CellStyle `json:"style,omitempty"`
}

// EncodePuzzle writes a versioned JSON document with derived display symbols.
// It checks the wire contract and grid structure. Game rules are checked by the game.
func EncodePuzzle(w io.Writer, puzzle Puzzle, mapper SymbolMapper) error {
	if err := checkMetadata(puzzle.Game, puzzle.Level, mapper); err != nil {
		return err
	}

	problem, err := encodeGrid(puzzle.Problem, mapper)
	if err != nil {
		return fmt.Errorf("problem: %w", err)
	}
	doc := wirePuzzle{
		SchemaVersion: SchemaVersion,
		Game:          puzzle.Game,
		Level:         puzzle.Level,
		Problem:       problem,
	}
	if puzzle.Seed != nil {
		seed := strconv.FormatInt(*puzzle.Seed, 10)
		doc.Seed = &seed
	}
	if puzzle.Solution != nil {
		doc.Solution, err = encodeGrid(*puzzle.Solution, mapper)
		if err != nil {
			return fmt.Errorf("solution: %w", err)
		}
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(doc)
}

// DecodePuzzle reads one versioned JSON document and verifies each display
// symbol using the supplied mapper. Callers select a mapper for the document's game.
func DecodePuzzle(r io.Reader, mapper SymbolMapper) (Puzzle, error) {
	var doc wirePuzzle
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&doc); err != nil {
		return Puzzle{}, fmt.Errorf("decode puzzle: %w", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		if err != nil {
			return Puzzle{}, fmt.Errorf("after puzzle: %w", err)
		}
		return Puzzle{}, errors.New("expected one JSON puzzle document")
	}
	if doc.SchemaVersion != SchemaVersion {
		return Puzzle{}, fmt.Errorf("unsupported schemaVersion %d", doc.SchemaVersion)
	}
	if err := checkMetadata(doc.Game, doc.Level, mapper); err != nil {
		return Puzzle{}, err
	}
	if doc.Problem == nil {
		return Puzzle{}, errors.New("missing problem grid")
	}

	puzzle := Puzzle{Game: doc.Game, Level: doc.Level}
	if doc.Seed != nil {
		seed, err := strconv.ParseInt(*doc.Seed, 10, 64)
		if err != nil {
			return Puzzle{}, fmt.Errorf("invalid seed: %w", err)
		}
		puzzle.Seed = &seed
	}
	problem, err := decodeGrid(*doc.Problem, mapper)
	if err != nil {
		return Puzzle{}, fmt.Errorf("problem: %w", err)
	}
	puzzle.Problem = problem
	if doc.Solution != nil {
		solution, err := decodeGrid(*doc.Solution, mapper)
		if err != nil {
			return Puzzle{}, fmt.Errorf("solution: %w", err)
		}
		puzzle.Solution = &solution
	}
	return puzzle, nil
}

func checkMetadata(game string, level Level, mapper SymbolMapper) error {
	if game == "" {
		return errors.New("missing game")
	}
	if mapper == nil {
		return errors.New("missing symbol mapper")
	}
	if level != "" {
		return level.Validate()
	}
	return nil
}

func encodeGrid(grid Grid, mapper SymbolMapper) (*wireGrid, error) {
	if err := grid.Validate(); err != nil {
		return nil, err
	}
	doc := &wireGrid{
		Rows:  grid.Rows,
		Cols:  grid.Cols,
		Cells: make([]wireCell, len(grid.Cells)),
		Style: grid.Style,
	}
	for i, cell := range grid.Cells {
		symbol, err := displaySymbol(cell.Value, mapper)
		if err != nil {
			return nil, fmt.Errorf("cell %d: %w", i, err)
		}
		doc.Cells[i] = wireCell{
			Value: &grid.Cells[i].Value, Symbol: &symbol,
			Given: cell.Given, RegionID: cell.RegionID, Style: cell.Style,
		}
	}
	for i := range grid.Edges {
		edge := &grid.Edges[i]
		doc.Edges = append(doc.Edges, wireEdge{
			wirePosition: wirePosition{Row: &edge.Row, Col: &edge.Col},
			Orientation:  edge.Orientation,
			Boundary:     edge.Boundary,
			Relation:     edge.Relation,
			Style:        edge.Style,
		})
	}
	for i := range grid.Nodes {
		node := &grid.Nodes[i]
		doc.Nodes = append(doc.Nodes, wireNode{
			wirePosition: wirePosition{Row: &node.Row, Col: &node.Col},
			Style:        node.Style,
		})
	}
	return doc, nil
}

func decodeGrid(doc wireGrid, mapper SymbolMapper) (Grid, error) {
	grid := Grid{
		Rows:  doc.Rows,
		Cols:  doc.Cols,
		Cells: make([]Cell, len(doc.Cells)),
		Style: doc.Style,
	}
	for i, edge := range doc.Edges {
		if edge.Row == nil || edge.Col == nil {
			return Grid{}, fmt.Errorf("%w: edge %d requires row and col", ErrTopology, i)
		}
		grid.Edges = append(grid.Edges, Edge{
			EdgeKey:  EdgeKey{Row: *edge.Row, Col: *edge.Col, Orientation: edge.Orientation},
			Boundary: edge.Boundary, Relation: edge.Relation, Style: edge.Style,
		})
	}
	for i, node := range doc.Nodes {
		if node.Row == nil || node.Col == nil {
			return Grid{}, fmt.Errorf("%w: node %d requires row and col", ErrTopology, i)
		}
		grid.Nodes = append(grid.Nodes, Node{Row: *node.Row, Col: *node.Col, Style: node.Style})
	}
	if err := grid.Validate(); err != nil {
		return Grid{}, err
	}
	for i, cell := range doc.Cells {
		if cell.Value == nil || cell.Symbol == nil {
			return Grid{}, fmt.Errorf("cell %d: value and symbol are required", i)
		}
		symbol, err := displaySymbol(*cell.Value, mapper)
		if err != nil {
			return Grid{}, fmt.Errorf("cell %d: %w", i, err)
		}
		if *cell.Symbol != symbol {
			return Grid{}, fmt.Errorf("cell %d: symbol %q does not match value %d", i, *cell.Symbol, *cell.Value)
		}
		grid.Cells[i] = Cell{
			Value: *cell.Value, Given: cell.Given,
			RegionID: cell.RegionID, Style: cell.Style,
		}
	}
	return grid, nil
}

func displaySymbol(value Value, mapper SymbolMapper) (string, error) {
	symbol, err := mapper(value)
	if err != nil {
		return "", err
	}
	if symbol == 0 {
		return "", nil
	}
	if !utf8.ValidRune(symbol) {
		return "", fmt.Errorf("%w: mapper returned invalid Unicode rune %U", ErrValue, symbol)
	}
	return string(symbol), nil
}
