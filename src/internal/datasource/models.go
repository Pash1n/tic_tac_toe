package datasource

import "src/internal/domain"

type GameData struct {
	ID    string
	Board domain.Board
	Turn  int
}
