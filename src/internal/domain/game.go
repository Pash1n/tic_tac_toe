package domain

import "github.com/google/uuid"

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
