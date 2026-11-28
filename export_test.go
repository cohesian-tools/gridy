package gridy

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

func testSymbol(value Value) (rune, error) {
	switch value {
	case -1:
		return '☾', nil
	case 0:
		return 0, nil
	case 1:
		return '☀', nil
	default:
		return 0, ErrValue
	}
}

func TestPuzzleJSONRoundTrip(t *testing.T) {
	grid, err := New(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	blank, zero, hidden, region := "", 0.0, false, 0
	dash := []float64{}
	grid.Style = &GridStyle{Background: &blank}
	grid.Cells[0] = Cell{Value: -1, Given: true, RegionID: &region, Style: &CellStyle{SymbolColor: &blank}}
	grid.Edges = []Edge{{
		EdgeKey:  EdgeKey{Col: 1, Orientation: Vertical},
		Boundary: "region",
		Relation: Equal,
		Style:    &EdgeStyle{Width: &zero, Dash: &dash, Visible: &hidden},
	}}
	grid.Nodes = []Node{
		{Row: 1, Col: 2, Style: &NodeStyle{Radius: &zero, Visible: &hidden}},
		{Row: 1, Col: 1},
	}
	answer := grid.Clone()
	answer.Cells[1].Value = 1

	for _, seed := range []int64{math.MinInt64, 0, math.MaxInt64} {
		original := Puzzle{Game: "example", Level: Expert, Seed: &seed, Problem: grid, Solution: &answer}
		var encoded bytes.Buffer
		if err := EncodePuzzle(&encoded, original, testSymbol); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{`"symbol": "☾"`, `"symbol": ""`, `"symbol": "☀"`, `"width": 0`, `"visible": false`, `"dash": []`, `"regionId": 0`, `"background": ""`, `"relation": "equal"`} {
			if !strings.Contains(encoded.String(), want) {
				t.Errorf("missing %s", want)
			}
		}
		decoded, err := DecodePuzzle(&encoded, testSymbol)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(decoded, original) {
			t.Fatalf("round trip mismatch for seed %d: decoded %+v, want %+v", seed, decoded, original)
		}
	}
}

func TestDecodeRejectsInvalidDocuments(t *testing.T) {
	cell := `"cells":[{"value":0,"symbol":"","given":false}]`
	valid := `{"schemaVersion":1,"game":"example","seed":"-9223372036854775808","problem":{"rows":1,"cols":1,` + cell + `}}`
	if _, err := DecodePuzzle(strings.NewReader(valid), testSymbol); err != nil {
		t.Fatal(err)
	}

	tests := map[string]string{
		"wrong version":       strings.Replace(valid, `"schemaVersion":1`, `"schemaVersion":2`, 1),
		"wrong cell count":    strings.Replace(valid, `"rows":1`, `"rows":2`, 1),
		"missing value":       strings.Replace(valid, `"value":0,`, "", 1),
		"missing symbol":      strings.Replace(valid, `"symbol":"",`, "", 1),
		"inconsistent symbol": strings.Replace(valid, `"symbol":""`, `"symbol":"☀"`, 1),
		"unknown value":       strings.Replace(valid, `"value":0`, `"value":2`, 1),
		"overflowing value":   strings.Replace(valid, `"value":0`, `"value":256`, 1),
		"numeric seed":        strings.Replace(valid, `"-9223372036854775808"`, "42", 1),
		"trailing document":   valid + "null",
		"duplicate edges": strings.Replace(valid, cell, cell+
			`,"edges":[{"row":1,"col":0,"orientation":"horizontal"},{"row":1,"col":0,"orientation":"horizontal"}]`, 1),
		"out-of-bounds edge": strings.Replace(valid, cell, cell+
			`,"edges":[{"row":1,"col":0,"orientation":"vertical"}]`, 1),
		"missing edge coordinate": strings.Replace(valid, cell, cell+
			`,"edges":[{"col":0,"orientation":"horizontal"}]`, 1),
		"duplicate nodes": strings.Replace(valid, cell, cell+
			`,"nodes":[{"row":1,"col":1},{"row":1,"col":1}]`, 1),
		"out-of-bounds node": strings.Replace(valid, cell, cell+
			`,"nodes":[{"row":1,"col":2}]`, 1),
		"null node": strings.Replace(valid, cell, cell+`,"nodes":[null]`, 1),
	}
	for name, doc := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := DecodePuzzle(strings.NewReader(doc), testSymbol); err == nil {
				t.Fatal("invalid document accepted")
			}
		})
	}
}

func TestEncodeRejectsInvalidRune(t *testing.T) {
	grid, err := New(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	mapper := func(Value) (rune, error) { return 0xd800, nil }
	var output bytes.Buffer
	if err := EncodePuzzle(&output, Puzzle{Game: "example", Problem: grid}, mapper); !errors.Is(err, ErrValue) || output.Len() != 0 {
		t.Fatalf("invalid rune produced %q, error %v", &output, err)
	}
}
