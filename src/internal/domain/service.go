package domain

import (
	"errors"
)

type Repository interface {
	SaveGame(Game)
	GetGame(string) (Game, error)
}

type GameService interface {
	CreateGame() string
	GetGame(string) (Game, error)
	GetNextMove(id string) (row, col int, err error)
	ValidateBoard(id string, newBoard Board) error
	IsGameOver(id string) (bool, int, error)
	UpdateBoard(id string, newBoard Board) error
}

func (s *gameService) UpdateBoard(id string, newBoard Board) error {
	game, err := s.Repo.GetGame(id)
	if err != nil {
		return errors.New("Такой игры нет")
	}

	err = s.ValidateBoard(id, newBoard)
	if err != nil {
		return err
	}

	game.Board = newBoard
	game.Turn = -game.Turn
	s.Repo.SaveGame(game)

	return nil
}

type gameService struct {
	Repo Repository
}

func NewGameService(repo Repository) GameService {
	return &gameService{
		Repo: repo,
	}
}

func (s *gameService) CreateGame() string {
	game := newGame()
	s.Repo.SaveGame(*game)
	return game.ID
}

func (s *gameService) GetGame(id string) (Game, error) {
	return s.Repo.GetGame(id)
}

func (s *gameService) GetNextMove(id string) (int, int, error) {
	game, err := s.Repo.GetGame(id)
	if err != nil {
		return -1, -1, errors.New("Такой игры нет")
	}
	isComputerX := game.Turn == X

	row, col := BestMove(game.Board, isComputerX)
	return row, col, nil
}

func (s *gameService) ValidateBoard(id string, newBoard Board) error {
	game, err := s.Repo.GetGame(id)
	if err != nil {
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
	if diffs > 1 {
		return errors.New("ЧИТЕР")
	} else if diffs == 0 {
		return errors.New("ЗАБЫЛ СХОДИТЬ")
	}
	return nil
}

func (s *gameService) IsGameOver(id string) (bool, int, error) {
	game, err := s.Repo.GetGame(id)
	if err != nil {
		return false, Empty, errors.New("Такой игры нет")
	}
	grade := Evaluate(game.Board)
	if grade == 10 {
		return true, X, nil
	} else if grade == -10 {
		return true, O, nil
	} else if !IsEmptyCells(game.Board) {
		return true, Empty, nil
	}
	return false, Empty, nil
}
