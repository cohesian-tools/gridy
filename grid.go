// Package gridy models rectangular grids and the game and export contracts.
package gridy

import (
	"errors"
	"fmt"
)

var (
	ErrShape      = errors.New("invalid grid shape")
	ErrCoordinate = errors.New("grid coordinate out of bounds")
	ErrTopology   = errors.New("invalid grid topology")
	ErrStyle      = errors.New("invalid visual style")
	ErrValue      = errors.New("invalid cell value")
)

// Value is a numeric symbol whose meaning is defined by a game.
type Value int8

type Cell struct {
	Value    Value      `json:"value"`
	Given    bool       `json:"given,omitempty"`
	RegionID *int       `json:"regionId,omitempty"`
	Style    *CellStyle `json:"style,omitempty"`
}

type EdgeOrientation string

const (
	Horizontal EdgeOrientation = "horizontal"
	Vertical   EdgeOrientation = "vertical"
)

// Side names the boundary of a cell.
type Side string

const (
	Top    Side = "top"
	Right  Side = "right"
	Bottom Side = "bottom"
	Left   Side = "left"
)

type EdgeRelation string

const (
	Equal   EdgeRelation = "equal"
	Unequal EdgeRelation = "unequal"
)

// EdgeKey identifies one shared segment by its top or left endpoint.
type EdgeKey struct {
	Row         int             `json:"row"`
	Col         int             `json:"col"`
	Orientation EdgeOrientation `json:"orientation"`
}

type Edge struct {
	EdgeKey
	Boundary string       `json:"boundary,omitempty"`
	Relation EdgeRelation `json:"relation,omitempty"`
	Style    *EdgeStyle   `json:"style,omitempty"`
}

type Node struct {
	Row   int        `json:"row"`
	Col   int        `json:"col"`
	Style *NodeStyle `json:"style,omitempty"`
}

// Grid stores cells in row-major order (row*Cols + col), with sparse edge and
// node attributes. Ordinary Go struct assignment shares slices and pointers.
// Use Clone when an independent grid is needed.
type Grid struct {
	Rows  int        `json:"rows"`
	Cols  int        `json:"cols"`
	Cells []Cell     `json:"cells"`
	Style *GridStyle `json:"style,omitempty"`
	Edges []Edge     `json:"edges,omitempty"`
	Nodes []Node     `json:"nodes,omitempty"`
}

func New(rows, cols int) (Grid, error) {
	n, err := cellCount(rows, cols)
	if err != nil {
		return Grid{}, err
	}
	return Grid{Rows: rows, Cols: cols, Cells: make([]Cell, n)}, nil
}

func cellCount(rows, cols int) (int, error) {
	maxInt := int(^uint(0) >> 1)
	if rows <= 0 || cols <= 0 || rows > maxInt/cols {
		return 0, fmt.Errorf("%w: dimensions %d×%d", ErrShape, rows, cols)
	}
	return rows * cols, nil
}

func (g Grid) checkShape() error {
	n, err := cellCount(g.Rows, g.Cols)
	if err != nil {
		return err
	}
	if len(g.Cells) != n {
		return fmt.Errorf("%w: have %d cells, want %d", ErrShape, len(g.Cells), n)
	}
	return nil
}

// At returns a detached copy of the cell at (row, col).
func (g Grid) At(row, col int) (Cell, error) {
	i, err := g.cellIndex(row, col)
	if err != nil {
		return Cell{}, err
	}
	return g.Cells[i].clone(), nil
}

// Set stores a detached copy of cell at (row, col).
func (g *Grid) Set(row, col int, cell Cell) error {
	i, err := g.cellIndex(row, col)
	if err != nil {
		return err
	}
	g.Cells[i] = cell.clone()
	return nil
}

func (g Grid) cellIndex(row, col int) (int, error) {
	if err := g.checkShape(); err != nil {
		return 0, err
	}
	if row < 0 || row >= g.Rows || col < 0 || col >= g.Cols {
		return 0, fmt.Errorf("%w: cell (%d, %d)", ErrCoordinate, row, col)
	}
	return row*g.Cols + col, nil
}

// CellEdge returns the canonical shared edge for a cell side.
func (g Grid) CellEdge(row, col int, side Side) (EdgeKey, error) {
	if _, err := g.cellIndex(row, col); err != nil {
		return EdgeKey{}, err
	}
	switch side {
	case Top:
		return EdgeKey{Row: row, Col: col, Orientation: Horizontal}, nil
	case Right:
		return EdgeKey{Row: row, Col: col + 1, Orientation: Vertical}, nil
	case Bottom:
		return EdgeKey{Row: row + 1, Col: col, Orientation: Horizontal}, nil
	case Left:
		return EdgeKey{Row: row, Col: col, Orientation: Vertical}, nil
	default:
		return EdgeKey{}, fmt.Errorf("%w: unknown cell side %q", ErrTopology, side)
	}
}

// Validate checks shape, topology, and typed visual attributes.
// The game validates the numeric and semantic rules of its cells.
func (g Grid) Validate() error {
	if err := g.checkShape(); err != nil {
		return err
	}
	if g.Style != nil {
		if err := g.Style.Edge.validate(); err != nil {
			return fmt.Errorf("default edge: %w", err)
		}
		if err := g.Style.Node.validate(); err != nil {
			return fmt.Errorf("default node: %w", err)
		}
	}

	edges := make(map[EdgeKey]struct{}, len(g.Edges))
	for _, edge := range g.Edges {
		if err := g.checkEdge(edge.EdgeKey); err != nil {
			return err
		}
		if _, exists := edges[edge.EdgeKey]; exists {
			return fmt.Errorf("%w: duplicate %s edge (%d, %d)", ErrTopology, edge.Orientation, edge.Row, edge.Col)
		}
		edges[edge.EdgeKey] = struct{}{}
		if edge.Relation != "" && edge.Relation != Equal && edge.Relation != Unequal {
			return fmt.Errorf("%w: unknown edge relation %q", ErrTopology, edge.Relation)
		}
		if err := edge.Style.validate(); err != nil {
			return fmt.Errorf("%s edge (%d, %d): %w", edge.Orientation, edge.Row, edge.Col, err)
		}
	}

	nodes := make(map[[2]int]struct{}, len(g.Nodes))
	for _, node := range g.Nodes {
		if node.Row < 0 || node.Row > g.Rows || node.Col < 0 || node.Col > g.Cols {
			return fmt.Errorf("%w: node (%d, %d)", ErrCoordinate, node.Row, node.Col)
		}
		key := [2]int{node.Row, node.Col}
		if _, exists := nodes[key]; exists {
			return fmt.Errorf("%w: duplicate node (%d, %d)", ErrTopology, node.Row, node.Col)
		}
		nodes[key] = struct{}{}
		if err := node.Style.validate(); err != nil {
			return fmt.Errorf("node (%d, %d): %w", node.Row, node.Col, err)
		}
	}
	return nil
}

func (g Grid) checkEdge(key EdgeKey) error {
	var inBounds bool
	switch key.Orientation {
	case Horizontal:
		inBounds = key.Row >= 0 && key.Row <= g.Rows && key.Col >= 0 && key.Col < g.Cols
	case Vertical:
		inBounds = key.Row >= 0 && key.Row < g.Rows && key.Col >= 0 && key.Col <= g.Cols
	default:
		return fmt.Errorf("%w: unknown edge orientation %q", ErrTopology, key.Orientation)
	}
	if !inBounds {
		return fmt.Errorf("%w: %s edge (%d, %d)", ErrCoordinate, key.Orientation, key.Row, key.Col)
	}
	return nil
}

func (g Grid) Clone() Grid {
	out := g
	out.Cells = cloneSlice(g.Cells)
	for i := range out.Cells {
		out.Cells[i] = out.Cells[i].clone()
	}
	out.Style = g.Style.clone()
	out.Edges = cloneSlice(g.Edges)
	for i := range out.Edges {
		out.Edges[i].Style = out.Edges[i].Style.clone()
	}
	out.Nodes = cloneSlice(g.Nodes)
	for i := range out.Nodes {
		out.Nodes[i].Style = out.Nodes[i].Style.clone()
	}
	return out
}

func (c Cell) clone() Cell {
	c.RegionID = clonePointer(c.RegionID)
	c.Style = c.Style.clone()
	return c
}

func cloneSlice[T any](slice []T) []T {
	if slice == nil {
		return nil
	}
	return append(make([]T, 0, len(slice)), slice...)
}

func clonePointer[T any](p *T) *T {
	if p == nil {
		return nil
	}
	value := *p
	return &value
}
