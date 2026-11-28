package queens

import (
	"fmt"
	"math/bits"
	"math/rand/v2"

	"github.com/cohesian-tools/gridy"
)

const maxAttempts = 1024

// Generate creates a uniquely solvable 7×7 puzzle with connected regions.
// Medium boards need unit-based elimination in addition to single candidates.
func (game Game) Generate(opts gridy.GenerateOptions) (gridy.Puzzle, error) {
	if err := opts.Level.Validate(); err != nil {
		return gridy.Puzzle{}, err
	}
	if opts.Level != gridy.Easy && opts.Level != gridy.Medium {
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
		if !ok || !matchesLevel(candidate, opts.Level) || candidate.search(2, nil, nil) != 1 {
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

func matchesLevel(b board, level gridy.Level) bool {
	singles := solvesBySingles(b)
	if level == gridy.Easy {
		return singles
	}
	return !singles && solvesWithElimination(b, true)
}

func solvesBySingles(b board) bool {
	return solvesWithElimination(b, false)
}

func solvesWithElimination(b board, allowElimination bool) bool {
	const size = GeneratedSize
	// A 7×7 board fits in a uint64. Each unit is a mask of its member cells.
	var units [3 * size]uint64
	for i, region := range b.regions[:size*size] {
		cell := uint64(1) << i
		units[i/size] |= cell
		units[size+i%size] |= cell
		units[2*size+region] |= cell
	}

	var conflicts [size * size]uint64
	for i := range conflicts {
		row, col := i/size, i%size
		conflicts[i] = units[row] | units[size+col] | units[2*size+b.regions[i]]
		for r := max(0, row-1); r <= min(size-1, row+1); r++ {
			for c := max(0, col-1); c <= min(size-1, col+1); c++ {
				conflicts[i] |= 1 << (r*size + c)
			}
		}
	}

	open := (uint64(1) << (size * size)) - 1
	var covered uint32
	for placed := 0; placed < size; {
		var single uint64
		for unit, members := range units {
			if covered&(1<<unit) != 0 {
				continue
			}
			options := members & open
			if options == 0 {
				return false
			}
			if options&(options-1) == 0 {
				single = options
				break
			}
		}
		if single == 0 {
			if !allowElimination {
				return false
			}
			remaining := eliminateUnitConflicts(open, covered, units, conflicts)
			if remaining == open {
				return false
			}
			open = remaining
			continue
		}
		i := bits.TrailingZeros64(single)
		row, col := i/size, i%size
		for _, unit := range [3]int{row, size + col, 2*size + b.regions[i]} {
			covered |= 1 << unit
		}
		open &^= conflicts[i]
		placed++
	}
	return true
}

func eliminateUnitConflicts(open uint64, covered uint32, units [3 * GeneratedSize]uint64, conflicts [GeneratedSize * GeneratedSize]uint64) uint64 {
	var eliminated uint64
	for unit, members := range units {
		if covered&(1<<unit) != 0 {
			continue
		}
		// This unit needs a queen in one of its candidates. Any cell
		// conflicting with every candidate can be eliminated.
		choices := members & open
		blocked := open &^ choices
		for remaining := choices; remaining != 0 && blocked != 0; remaining &= remaining - 1 {
			blocked &= conflicts[bits.TrailingZeros64(remaining)]
		}
		eliminated |= blocked
	}
	return open &^ eliminated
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
