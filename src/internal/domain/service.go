package domain

import (
	"errors"
)

type gameService struct {
	repo Repository
}

func NewGameService(repo Repository) *gameService {
	return &gameService{
		repo: repo,
	}
}

func (s *gameService) GetGame(id string) (Game, error) {
	return s.repo.FindByID(id)
}

func (s *gameService) SaveGame(g Game) {
	s.repo.SaveGame(g)
}

func (s *gameService) UpdateBoard(id string, newBoard Board) (Game, error) {
	game, err := s.repo.FindByID(id)
	if err != nil {
		return Game{}, errors.New("Нет игры с таким ID")
	}

	err = s.ValidateBoard(game, newBoard)
	if err != nil {
		return Game{}, err
	}

	game.Board = newBoard
	game.Turn = -game.Turn
	s.repo.SaveGame(game)

	return game, nil
}

func (s *gameService) CreateGame() string {
	game := newGame()
	s.repo.SaveGame(*game)
	return game.ID
}

func (s *gameService) GetNextMove(id string) (int, int, error) {
	game, err := s.repo.FindByID(id)
	if err != nil {
		return -1, -1, errors.New("Нет игры с таким ID")
	}
	isComputerX := game.Turn == X

	row, col := BestMove(game.Board, isComputerX)
	return row, col, nil
}

func (s *gameService) ValidateBoard(game Game, newBoard Board) error {
	diffs := 0
	for i := range 3 {
		for j := range 3 {
			if game.Board[i][j] != newBoard[i][j] {
				if game.Board[i][j] != Empty {
					return errors.New("Эй читер, не затирай ходы")
				}
				diffs++
			}
		}
	}
	if diffs > 1 {
		return errors.New("Эй читер, ходи один раз")
	} else if diffs == 0 {
		return errors.New("Забыл сходить")
	}
	return nil
}

func (s *gameService) IsGameOver(id string) (bool, error) {
	game, err := s.repo.FindByID(id)
	if err != nil {
		return false, errors.New("Нет игры с таким ID")
	}
	grade := Evaluate(game.Board)
	if grade == MaxGrade {
		return true, nil
	} else if grade == MinGrade {
		return true, nil
	} else if !IsEmptyCells(game.Board) {
		return true, nil
	}
	return false, nil
}
