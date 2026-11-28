package gridy

import (
	"fmt"
	"math"
)

// GridStyle provides the grid background and defaults for its primitives.
type GridStyle struct {
	Background *string    `json:"background,omitempty"`
	Cell       *CellStyle `json:"cell,omitempty"`
	Edge       *EdgeStyle `json:"edge,omitempty"`
	Node       *NodeStyle `json:"node,omitempty"`
}

type CellStyle struct {
	Fill        *string `json:"fill,omitempty"`
	SymbolColor *string `json:"symbolColor,omitempty"`
}

type EdgeStyle struct {
	Stroke  *string    `json:"stroke,omitempty"`
	Width   *float64   `json:"width,omitempty"`
	Dash    *[]float64 `json:"dash,omitempty"`
	Visible *bool      `json:"visible,omitempty"`
}

type NodeStyle struct {
	Fill    *string  `json:"fill,omitempty"`
	Stroke  *string  `json:"stroke,omitempty"`
	Radius  *float64 `json:"radius,omitempty"`
	Visible *bool    `json:"visible,omitempty"`
}

func (s *GridStyle) clone() *GridStyle {
	if s == nil {
		return nil
	}
	return &GridStyle{
		Background: clonePointer(s.Background),
		Cell:       s.Cell.clone(),
		Edge:       s.Edge.clone(),
		Node:       s.Node.clone(),
	}
}

func (s *CellStyle) clone() *CellStyle {
	if s == nil {
		return nil
	}
	return &CellStyle{Fill: clonePointer(s.Fill), SymbolColor: clonePointer(s.SymbolColor)}
}

func (s *EdgeStyle) clone() *EdgeStyle {
	if s == nil {
		return nil
	}
	out := &EdgeStyle{
		Stroke:  clonePointer(s.Stroke),
		Width:   clonePointer(s.Width),
		Visible: clonePointer(s.Visible),
	}
	if s.Dash != nil {
		dash := cloneSlice(*s.Dash)
		out.Dash = &dash
	}
	return out
}

func (s *NodeStyle) clone() *NodeStyle {
	if s == nil {
		return nil
	}
	return &NodeStyle{
		Fill:    clonePointer(s.Fill),
		Stroke:  clonePointer(s.Stroke),
		Radius:  clonePointer(s.Radius),
		Visible: clonePointer(s.Visible),
	}
}

func (s *EdgeStyle) validate() error {
	if s == nil {
		return nil
	}
	if s.Width != nil && !validLength(*s.Width) {
		return fmt.Errorf("%w: edge width must be finite and nonnegative", ErrStyle)
	}
	if s.Dash != nil {
		if *s.Dash == nil {
			return fmt.Errorf("%w: use an empty dash array for a solid edge", ErrStyle)
		}
		for _, length := range *s.Dash {
			if !validLength(length) {
				return fmt.Errorf("%w: dash lengths must be finite and nonnegative", ErrStyle)
			}
		}
	}
	return nil
}

func (s *NodeStyle) validate() error {
	if s != nil && s.Radius != nil && !validLength(*s.Radius) {
		return fmt.Errorf("%w: node radius must be finite and nonnegative", ErrStyle)
	}
	return nil
}

func validLength(value float64) bool {
	return value >= 0 && !math.IsInf(value, 0)
}
