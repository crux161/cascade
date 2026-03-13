package engine

type Block byte

const (
	Empty Block = iota
	BlockI
	BlockJ
	BlockL
	BlockO
	BlockS
	BlockT
	BlockZ
)

type Point struct{ X, Y int }

type ActivePiece struct {
	Type     Block
	Rotation int // 0: North, 1: East, 2: South, 3: West
	Pos      Point
}

// BaseShapes defines the default 4x4 grid for each Tetromino
var BaseShapes = map[Block][4][4]bool{
	BlockI: {
		{false, false, false, false},
		{true, true, true, true},
		{false, false, false, false},
		{false, false, false, false},
	},
	BlockJ: {
		{true, false, false, false},
		{true, true, true, false},
		{false, false, false, false},
		{false, false, false, false},
	},
	BlockL: {
		{false, false, true, false},
		{true, true, true, false},
		{false, false, false, false},
		{false, false, false, false},
	},
	BlockO: {
		{false, true, true, false},
		{false, true, true, false},
		{false, false, false, false},
		{false, false, false, false},
	},
	BlockS: {
		{false, true, true, false},
		{true, true, false, false},
		{false, false, false, false},
		{false, false, false, false},
	},
	BlockT: {
		{false, true, false, false},
		{true, true, true, false},
		{false, false, false, false},
		{false, false, false, false},
	},
	BlockZ: {
		{true, true, false, false},
		{false, true, true, false},
		{false, false, false, false},
		{false, false, false, false},
	},
}

// GetMatrix mathematically rotates the base shape based on the current Rotation state
func (p *ActivePiece) GetMatrix() [4][4]bool {
	matrix := BaseShapes[p.Type]
	for r := 0; r < p.Rotation; r++ {
		var next [4][4]bool
		// 90-degree clockwise rotation
		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				next[j][3-i] = matrix[i][j]
			}
		}
		matrix = next
	}
	return matrix
}
