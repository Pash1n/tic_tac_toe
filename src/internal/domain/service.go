package domain

import "github.com/google/uuid"

type GameService interface {
	GetNextMove(gameID uuid.UUID) (row, col int, err error)
	ValidateBoard(gameID uuid.UUID, newBoard Board) error
	IsGameOver(gameID uuid.UUID) (bool, error)
}
