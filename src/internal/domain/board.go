package domain

const (
	Empty = 0
	X     = 1
	O     = -1
)

type Board [3][3]int

func NewBoard() Board {
	return Board{}
}

func CopyBoard(old Board) Board {
	var new Board
	for i := range 3 {
		for j := range 3 {
			new[i][j] = old[i][j]
		}
	}
	return new
}
