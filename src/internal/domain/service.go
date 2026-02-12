package domain

import (
	"errors"

	"github.com/google/uuid"
)

type GameService interface {
	GetNextMove(gameID uuid.UUID) (row, col int, err error)
	ValidateBoard(gameID uuid.UUID, newBoard Board) error
	IsGameOver(gameID uuid.UUID) (bool, error)
}

type gameService struct {
	games map[uuid.UUID]Game
}

func (s *gameService) GetNextMove(id uuid.UUID) (int, int, error) {
	game, ok := s.games[id]
	if !ok {
		return -1, -1, errors.New("Такой игры нет")
	}
	row, col := BestMove(game.Board)
	return row, col, nil
}

func (s *gameService) ValidateBoard(id uuid.UUID, newBoard Board) error {
	game, ok := s.games[id]
	if !ok {
		return errors.New("Такой игры нет")
	}
	diffs := 0
	for i := range 3 {
		for j := range 3 {
			if game.Board[i][j] != newBoard[i][j] {
				if game.Board[i][j] != Empty {
					return errors.New("ЧИТЕР")
				}
				diffs++
			}
		}
	}
	if diffs != 1 {
		return errors.New("ЧИТЕР")
	}
	return nil
}

func (s *gameService) IsGameOver(id uuid.UUID) (bool, error) {
	game, ok := s.games[id]
	if !ok {
		return false, errors.New("Такой игры нет")
	}
	grade := Evaluate(game.Board)
	if grade == 10 || grade == -10 || !IsEmptyCells(game.Board) {
		return true, nil
	}
	return false, nil
}
