package domain

import (
	"errors"
)

type GameService interface {
	GetNextMove(id string) (row, col int, err error)
	ValidateBoard(id string, newBoard Board) error
	IsGameOver(id string) (bool, error)
}

type gameService struct {
	games map[string]Game
}

func NewGameService() GameService {
	return &gameService{
		games: make(map[string]Game),
	}
}

func (s *gameService) CreateGame() string {
	game := newGame()
	s.games[game.ID] = *game
	return game.ID
}

func (s *gameService) GetNextMove(id string) (int, int, error) {
	game, ok := s.games[id]
	if !ok {
		return -1, -1, errors.New("Такой игры нет")
	}
	row, col := BestMove(game.Board)
	return row, col, nil
}

func (s *gameService) ValidateBoard(id string, newBoard Board) error {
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

func (s *gameService) IsGameOver(id string) (bool, error) {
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
