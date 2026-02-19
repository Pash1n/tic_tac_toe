package domain

import "github.com/google/uuid"

const (
	Empty = 0
	X     = 1
	O     = -1
)

const (
	MaxGrade = 10
	MinGrade = -10
	WinSum   = 3
	LoseSum  = -3
	MinInf   = -999
	MaxInf   = 999
)

type Board [3][3]int

type Game struct {
	ID    string
	Board Board
	Turn  int
}

func newGame() *Game {
	return &Game{
		ID:    uuid.New().String(),
		Board: Board{},
		Turn:  X,
	}
}
