package queens

import (
	"fmt"
	"math/rand/v2"

	"github.com/cohesian-tools/gridy"
)

const (
	maxAttempts      = 1024
	advancedAttempts = 65536
)

// Generate creates a uniquely solvable puzzle with connected regions.
func (game Game) Generate(opts gridy.GenerateOptions) (gridy.Puzzle, error) {
	if err := opts.Level.Validate(); err != nil {
		return gridy.Puzzle{}, err
	}
	rng := rand.New(rand.NewPCG(uint64(opts.Seed), 0x517565656e73))
	attempts := maxAttempts
	if opts.Level == gridy.Hard || opts.Level == gridy.Expert {
		attempts = advancedAttempts
	}

	// Row regions impose only the placement rules while picking an answer.
	start := board{size: GeneratedSize}
	for i := range start.regions[:GeneratedSize*GeneratedSize] {
		start.regions[i] = i / GeneratedSize
	}
	for attempt := 0; attempt < attempts; attempt++ {
		var answer placement
		if start.search(1, &answer, rng) == 0 {
			break
		}
		candidate, ok := growRegions(answer, rng, opts.Level != gridy.Expert)
		if !ok || candidate.search(2, nil, nil) != 1 || !matchesLevel(candidate, opts.Level) {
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
	return gridy.Puzzle{}, fmt.Errorf("%w: level %s, seed %d, limit %d", ErrGeneration, opts.Level, opts.Seed, attempts)
}

func growRegions(answer placement, rng *rand.Rand, pinSingleton bool) (board, bool) {
	const size = GeneratedSize
	b := board{size: size}
	for i := range b.regions[:size*size] {
		b.regions[i] = -1
	}
	var sizes [size]int
	var frontiers [size][]int
	singleton := -1
	if pinSingleton {
		singleton = rng.IntN(size)
	}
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
