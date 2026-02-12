package domain

import "github.com/google/uuid"

type Game struct {
	id    string
	board Board
	Turn  int
}

func newGame() *Game {
	return &Game{
		id:    uuid.New().String(),
		board: Board{},
		Turn:  X,
	}
}
