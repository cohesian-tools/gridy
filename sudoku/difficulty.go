package sudoku

import (
	"github.com/cohesian-tools/gridy"
)

func matchesLevel(b board, level gridy.Level) bool {
	switch level {
	case gridy.Easy:
		return solvesBySingles(b)
	case gridy.Medium:
		return !solvesBySingles(b) && solvesWithSingles(b, true)
	case gridy.Hard, gridy.Expert:
		solved, probes := b.deduceWithProbes()
		return solved && (level == gridy.Hard && probes == 1 ||
			level == gridy.Expert && probes >= 2)
	default:
		return false
	}
}

func solvesBySingles(b board) bool {
	return solvesWithSingles(b, false)
}

func solvesWithSingles(b board, includeHidden bool) bool {
	solved, _ := b.placeSingles(includeHidden)
	return solved
}

// placeSingles stops when the board is solved, a contradiction is found, or
// there are no more singles. possible is false only on a contradiction.
func (b *board) placeSingles(includeHidden bool) (solved, possible bool) {
	for {
		i, candidates := b.next()
		if i == -1 {
			return true, true
		}
		if candidates == 0 {
			return false, false
		}
		if candidates&(candidates-1) != 0 {
			if !includeHidden {
				return false, true
			}
			i, candidates = b.hiddenSingle()
			if i < 0 {
				return false, true
			}
		}
		b.place(i, candidates)
	}
}

func (b *board) deduceWithProbes() (solved bool, probes int) {
	for {
		solved, possible := b.placeSingles(true)
		if solved || !possible {
			return solved, probes
		}
		i, digit := b.probe()
		if i == -1 || digit == 0 {
			return false, probes
		}
		b.place(i, digit)
		probes++
	}
}

// probe tries each candidate in a copy. If all but one lead to a
// contradiction, the remaining digit is forced. Zero means none survived.
func (b board) probe() (int, mask) {
	for i, digit := range b.cells {
		if digit != 0 {
			continue
		}
		var viable mask
		for choices := b.candidates(i); choices != 0; choices &= choices - 1 {
			digit := choices & -choices
			trial := b
			trial.place(i, digit)
			if _, possible := trial.placeSingles(true); possible {
				viable |= digit
				if viable&(viable-1) != 0 {
					break
				}
			}
		}
		if viable&(viable-1) == 0 {
			return i, viable
		}
	}
	return -1, 0
}

func (b *board) hiddenSingle() (int, mask) {
	var candidates [cellCount]mask
	for i, digit := range b.cells {
		if digit == 0 {
			candidates[i] = b.candidates(i)
		}
	}
	for group := 0; group < Size; group++ {
		var row, col, box [Size]int
		for i := 0; i < Size; i++ {
			row[i], col[i] = group*Size+i, i*Size+group
			boxRow := group/boxSize*boxSize + i/boxSize
			boxCol := group%boxSize*boxSize + i%boxSize
			box[i] = boxRow*Size + boxCol
		}
		for _, unit := range [3][Size]int{row, col, box} {
			var seen, repeated mask
			for _, i := range unit {
				repeated |= seen & candidates[i]
				seen |= candidates[i]
			}
			singles := seen &^ repeated
			if singles == 0 {
				continue
			}
			digit := singles & -singles
			for _, i := range unit {
				if candidates[i]&digit != 0 {
					return i, digit
				}
			}
		}
	}
	return -1, 0
}
