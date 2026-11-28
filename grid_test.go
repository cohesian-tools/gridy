package gridy

import (
	"errors"
	"math"
	"testing"
)

func TestGridCellAndCanonicalEdges(t *testing.T) {
	grid, err := New(2, 3)
	if err != nil {
		t.Fatal(err)
	}
	region := 0
	if err := grid.Set(1, 2, Cell{Value: -1, RegionID: &region}); err != nil {
		t.Fatal(err)
	}
	region = 9
	cell, err := grid.At(1, 2)
	if err != nil || cell.Value != -1 || cell.RegionID == nil || *cell.RegionID != 0 || grid.Cells[5].Value != -1 {
		t.Fatalf("row-major cell or detached Set failed: %+v, %v", cell, err)
	}
	*cell.RegionID = 4
	if *grid.Cells[5].RegionID != 0 {
		t.Fatal("At returned a pointer into the grid")
	}
	if _, err := grid.At(0, 3); !errors.Is(err, ErrCoordinate) {
		t.Fatalf("out-of-bounds At: %v", err)
	}
	if err := grid.Set(-1, 0, Cell{}); !errors.Is(err, ErrCoordinate) {
		t.Fatalf("out-of-bounds Set: %v", err)
	}

	right, err := grid.CellEdge(0, 0, Right)
	if err != nil {
		t.Fatal(err)
	}
	left, err := grid.CellEdge(0, 1, Left)
	if err != nil || right != left || left != (EdgeKey{Row: 0, Col: 1, Orientation: Vertical}) {
		t.Fatalf("shared vertical segment: right=%+v left=%+v err=%v", right, left, err)
	}
	bottom, err := grid.CellEdge(0, 2, Bottom)
	if err != nil {
		t.Fatal(err)
	}
	top, err := grid.CellEdge(1, 2, Top)
	if err != nil || top != bottom || top != (EdgeKey{Row: 1, Col: 2, Orientation: Horizontal}) {
		t.Fatalf("shared horizontal segment: bottom=%+v top=%+v err=%v", bottom, top, err)
	}
}

func TestGridValidation(t *testing.T) {
	grid, err := New(2, 3)
	if err != nil {
		t.Fatal(err)
	}
	grid.Edges = []Edge{
		{EdgeKey: EdgeKey{Row: 2, Col: 2, Orientation: Horizontal}},
		{EdgeKey: EdgeKey{Row: 1, Col: 3, Orientation: Vertical}},
	}
	grid.Nodes = []Node{{Row: 2, Col: 3}}
	if err := grid.Validate(); err != nil {
		t.Fatalf("valid perimeter attributes: %v", err)
	}
	tests := []struct {
		name   string
		change func(*Grid)
		want   error
	}{
		{"wrong cell count", func(g *Grid) { g.Cells = g.Cells[:2] }, ErrShape},
		{"duplicate edge", func(g *Grid) { g.Edges = append(g.Edges, g.Edges[0]) }, ErrTopology},
		{"horizontal bound", func(g *Grid) { g.Edges[0].Col = 3 }, ErrCoordinate},
		{"vertical bound", func(g *Grid) { g.Edges[1].Row = 2 }, ErrCoordinate},
		{"bad orientation", func(g *Grid) { g.Edges[0].Orientation = "diagonal" }, ErrTopology},
		{"bad relation", func(g *Grid) { g.Edges[0].Relation = "greater" }, ErrTopology},
		{"duplicate node", func(g *Grid) { g.Nodes = append(g.Nodes, g.Nodes[0]) }, ErrTopology},
		{"node bound", func(g *Grid) { g.Nodes[0].Row = 3 }, ErrCoordinate},
		{"nonfinite radius", func(g *Grid) {
			radius := math.Inf(1)
			g.Nodes[0].Style = &NodeStyle{Radius: &radius}
		}, ErrStyle},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			changed := grid.Clone()
			tc.change(&changed)
			if err := changed.Validate(); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}

	for _, dimensions := range [][2]int{{0, 2}, {2, -1}, {int(^uint(0) >> 1), 2}} {
		if _, err := New(dimensions[0], dimensions[1]); !errors.Is(err, ErrShape) {
			t.Errorf("New%v: %v", dimensions, err)
		}
	}
}

func TestCloneOwnsVisualMetadata(t *testing.T) {
	grid, err := New(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	color, width, visible, region := "#123", 2.0, true, 0
	dash := []float64{1, 2}
	grid.Style = &GridStyle{Background: &color, Edge: &EdgeStyle{Dash: &dash}}
	grid.Cells[0] = Cell{Value: 7, RegionID: &region, Style: &CellStyle{Fill: &color}}
	grid.Edges = []Edge{{
		EdgeKey: EdgeKey{Orientation: Horizontal},
		Style:   &EdgeStyle{Width: &width, Dash: &dash},
	}}
	grid.Nodes = []Node{{Style: &NodeStyle{Visible: &visible, Radius: &width}}}

	cloned := grid.Clone()
	cloned.Cells[0].Value = -1
	*cloned.Cells[0].RegionID = 9
	*cloned.Cells[0].Style.Fill = ""
	*cloned.Style.Background = ""
	(*cloned.Style.Edge.Dash)[0] = 0
	*cloned.Edges[0].Style.Width = 0
	(*cloned.Edges[0].Style.Dash)[1] = 0
	*cloned.Nodes[0].Style.Visible = false
	*cloned.Nodes[0].Style.Radius = 0
	if grid.Cells[0].Value != 7 || region != 0 || color != "#123" ||
		dash[0] != 1 || dash[1] != 2 || width != 2 || !visible {
		t.Fatalf("clone mutated its source: %+v", grid)
	}
}
