package queens

import (
	"fmt"
	"math/bits"
	"math/rand/v2"

	"github.com/cohesian-tools/gridy"
)

const maxAttempts = 1024

// Generate creates a connected, uniquely solvable 7×7 puzzle with no placed
// queens. Easy boards can be solved using single candidates in a unit.
func (game Game) Generate(opts gridy.GenerateOptions) (gridy.Puzzle, error) {
	if err := opts.Level.Validate(); err != nil {
		return gridy.Puzzle{}, err
	}
	if opts.Level != gridy.Easy {
		return gridy.Puzzle{}, fmt.Errorf("%w: %s for Queens", gridy.ErrUnsupportedLevel, opts.Level)
	}
	rng := rand.New(rand.NewPCG(uint64(opts.Seed), 0x517565656e73))

	// Row regions impose only the placement rules while picking an answer.
	start := board{size: GeneratedSize}
	for i := range start.regions[:GeneratedSize*GeneratedSize] {
		start.regions[i] = i / GeneratedSize
	}
	for attempt := 0; attempt < maxAttempts; attempt++ {
		var answer placement
		if start.search(1, &answer, rng) == 0 {
			break
		}
		candidate, ok := growRegions(answer, rng)
		if !ok || !solvesBySingles(candidate) || candidate.search(2, nil, nil) != 1 {
			continue
		}
		problem, err := makeGrid(candidate)
		if err != nil {
			return gridy.Puzzle{}, err
		}
		solution := problem.Clone()
		writeQueens(&solution, answer)
		if err := game.CheckSolution(problem, solution); err != nil {
			return gridy.Puzzle{}, err
		}
		return gridy.Puzzle{
			Game: Name, Level: opts.Level, Seed: &opts.Seed,
			Problem: problem, Solution: &solution,
		}, nil
	}
	return gridy.Puzzle{}, fmt.Errorf("%w: level %s, seed %d, limit %d", ErrGeneration, opts.Level, opts.Seed, maxAttempts)
}

func growRegions(answer placement, rng *rand.Rand) (board, bool) {
	const size = GeneratedSize
	b := board{size: size}
	for i := range b.regions[:size*size] {
		b.regions[i] = -1
	}
	var sizes [size]int
	var frontiers [size][]int
	singleton := rng.IntN(size)
	for region, column := range answer[:size] {
		i := region*size + columnIndex(column)
		b.regions[i] = region
		sizes[region] = 1
		if region != singleton {
			frontiers[region] = addNeighbors(frontiers[region], b, i)
		}
	}
	for assigned := size; assigned < size*size; {
		region := chooseRegion(frontiers, sizes, rng)
		if region == -1 {
			return board{}, false
		}
		active := frontiers[region]
		index := rng.IntN(len(active))
		cell := active[index]
		active[index] = active[len(active)-1]
		frontiers[region] = active[:len(active)-1]
		if b.regions[cell] >= 0 {
			continue
		}
		b.regions[cell] = region
		frontiers[region] = addNeighbors(frontiers[region], b, cell)
		sizes[region]++
		assigned++
	}
	singletons := 0
	for _, count := range sizes {
		if count == 1 {
			singletons++
		}
	}
	return b, singletons <= 2
}

func addNeighbors(frontier []int, b board, cell int) []int {
	for _, neighbor := range neighbors(b.size, cell) {
		if neighbor >= 0 && b.regions[neighbor] == -1 {
			frontier = append(frontier, neighbor)
		}
	}
	return frontier
}

func chooseRegion(frontiers [GeneratedSize][]int, sizes [GeneratedSize]int, rng *rand.Rand) int {
	weight := 0
	for region, frontier := range frontiers {
		if len(frontier) != 0 {
			weight += sizes[region]
		}
	}
	if weight == 0 {
		return -1
	}
	pick := rng.IntN(weight)
	for region, frontier := range frontiers {
		if len(frontier) != 0 {
			pick -= sizes[region]
			if pick < 0 {
				return region
			}
		}
	}
	return -1
}

func solvesBySingles(b board) bool {
	const size = GeneratedSize
	// A 7×7 board fits in a uint64. Each unit is a mask of its member cells.
	var units [3 * size]uint64
	for i, region := range b.regions[:size*size] {
		cell := uint64(1) << i
		units[i/size] |= cell
		units[size+i%size] |= cell
		units[2*size+region] |= cell
	}

	open := (uint64(1) << (size * size)) - 1
	var covered uint32
	for placed := 0; placed < size; placed++ {
		var single uint64
		for unit, members := range units {
			if covered&(1<<unit) != 0 {
				continue
			}
			if options := members & open; options != 0 && options&(options-1) == 0 {
				single = options
				break
			}
		}
		if single == 0 {
			return false
		}
		i := bits.TrailingZeros64(single)
		row, col := i/size, i%size
		for _, unit := range [3]int{row, size + col, 2*size + b.regions[i]} {
			open &^= units[unit]
			covered |= 1 << unit
		}
		for r := max(0, row-1); r <= min(size-1, row+1); r++ {
			for c := max(0, col-1); c <= min(size-1, col+1); c++ {
				open &^= 1 << (r*size + c)
			}
		}
	}
	return true
}

func makeGrid(b board) (gridy.Grid, error) {
	grid, err := gridy.New(b.size, b.size)
	if err != nil {
		return gridy.Grid{}, err
	}
	for i, region := range b.regions[:len(grid.Cells)] {
		grid.Cells[i].RegionID = &region
		row, col := i/b.size, i%b.size
		if row > 0 && b.regions[i-b.size] != region {
			grid.Edges = append(grid.Edges, regionEdge(row, col, gridy.Horizontal))
		}
		if col > 0 && b.regions[i-1] != region {
			grid.Edges = append(grid.Edges, regionEdge(row, col, gridy.Vertical))
		}
	}
	return grid, nil
}

func regionEdge(row, col int, orientation gridy.EdgeOrientation) gridy.Edge {
	return gridy.Edge{
		EdgeKey:  gridy.EdgeKey{Row: row, Col: col, Orientation: orientation},
		Boundary: RegionBoundary,
	}
}
