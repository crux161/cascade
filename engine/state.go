// engine/state.go
package engine

import (
	"math/rand"
)

const (
	BoardWidth  = 10
	BoardHeight = 20
)

type Board [BoardHeight][BoardWidth]Block

type Input byte

const (
	InputNone Input = iota
	InputLeft
	InputRight
	InputRotate
	InputSoftDrop
	InputTick // Gravity
)

type GameState struct {
	Grid       Board
	Current    ActivePiece
	NextPiece  Block
	Bag        []Block
	IsGameOver bool
	Score      int
	Lines      int
	rng        *rand.Rand
}

func NewGame(seed int64) GameState {
	// We use the seed so both players in P2P will get the exact same piece sequence!
	state := GameState{
		rng: rand.New(rand.NewSource(seed)),
		Bag: []Block{},
	}
	
	// Prime the pump
	state.NextPiece = state.popNextPiece()
	state.SpawnPiece(state.popNextPiece())
	return state
}

// popNextPiece implements the standard "7-Bag" randomizer
func (s *GameState) popNextPiece() Block {
	if len(s.Bag) == 0 {
		pieces := []Block{BlockI, BlockJ, BlockL, BlockO, BlockS, BlockT, BlockZ}
		s.rng.Shuffle(len(pieces), func(i, j int) {
			pieces[i], pieces[j] = pieces[j], pieces[i]
		})
		s.Bag = append(s.Bag, pieces...)
	}
	p := s.Bag[0]
	s.Bag = s.Bag[1:]
	return p
}

func (s *GameState) SpawnPiece(t Block) {
	s.Current = ActivePiece{
		Type:     t,
		Rotation: 0,
		Pos:      Point{X: 3, Y: 0}, // Top center
	}
	if s.CheckCollision(s.Current) {
		s.IsGameOver = true
	}
}

func (s *GameState) Tick(input Input) {
	if s.IsGameOver {
		return
	}

	nextPiece := s.Current

	switch input {
	case InputLeft:
		nextPiece.Pos.X--
	case InputRight:
		nextPiece.Pos.X++
	case InputRotate:
		nextPiece.Rotation = (nextPiece.Rotation + 1) % 4
	case InputSoftDrop, InputTick:
		nextPiece.Pos.Y++
	}

	if !s.CheckCollision(nextPiece) {
		s.Current = nextPiece
	} else if input == InputTick || input == InputSoftDrop {
		s.LockPiece()
		cleared := s.Grid.ClearLines()
		
		if cleared > 0 {
			s.Lines += cleared
			// Standard scoring rules: 100, 300, 500, 800
			points := []int{0, 100, 300, 500, 800}
			if cleared <= 4 {
				s.Score += points[cleared]
			}
		}
		
		// Pull the next piece from our bag!
		next := s.NextPiece
		s.NextPiece = s.popNextPiece()
		s.SpawnPiece(next)
	}
}

func (s *GameState) CheckCollision(p ActivePiece) bool {
	matrix := p.GetMatrix()
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if matrix[y][x] {
				boardX := p.Pos.X + x
				boardY := p.Pos.Y + y

				if boardX < 0 || boardX >= BoardWidth || boardY >= BoardHeight {
					return true
				}
				if boardY >= 0 && s.Grid[boardY][boardX] != Empty {
					return true
				}
			}
		}
	}
	return false
}

func (s *GameState) LockPiece() {
	matrix := s.Current.GetMatrix()
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if matrix[y][x] {
				boardX := s.Current.Pos.X + x
				boardY := s.Current.Pos.Y + y
				if boardY >= 0 && boardY < BoardHeight {
					s.Grid[boardY][boardX] = s.Current.Type
				}
			}
		}
	}
}
