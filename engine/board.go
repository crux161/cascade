// engine/board.go
package engine

// ClearLines scans the board from bottom to top, removing full rows
// and dropping the rows above them. Returns the number of lines cleared.
func (b *Board) ClearLines() int {
	linesCleared := 0

	// Scan from the bottom up
	for y := BoardHeight - 1; y >= 0; y-- {
		isFull := true
		for x := 0; x < BoardWidth; x++ {
			if b[y][x] == Empty {
				isFull = false
				break
			}
		}

		if isFull {
			linesCleared++
			// Shift everything above down by one row
			for dropY := y; dropY > 0; dropY-- {
				b[dropY] = b[dropY-1]
			}
			// Empty out the very top row
			b[0] = [BoardWidth]Block{}
			
			// Increment y so we re-check this row index on the next loop iteration,
			// since a new row just dropped into this slot.
			y++ 
		}
	}

	return linesCleared
}
