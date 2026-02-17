package domain

import (
	"errors"
)

type Repository interface {
	SaveGame(Game)
	GetGame(string) (Game, error)
}

func (s *GameService) GetGame(id string) (Game, error) {
	return s.repo.GetGame(id)
}

func (s *GameService) SaveGame(g Game) {
	s.repo.SaveGame(g)
}

func (s *GameService) UpdateBoard(id string, newBoard Board) (Game, error) {
	game, err := s.repo.GetGame(id)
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

type GameService struct {
	repo Repository
}

func NewGameService(repo Repository) *GameService {
	return &GameService{
		repo: repo,
	}
}

func (s *GameService) CreateGame() string {
	game := newGame()
	s.repo.SaveGame(*game)
	return game.ID
}

func (s *GameService) GetNextMove(id string) (int, int, error) {
	game, err := s.repo.GetGame(id)
	if err != nil {
		return -1, -1, errors.New("Нет игры с таким ID")
	}
	isComputerX := game.Turn == X

	row, col := BestMove(game.Board, isComputerX)
	return row, col, nil
}

func (s *GameService) ValidateBoard(game Game, newBoard Board) error {
	diffs := 0
	for i := range 3 {
		for j := range 3 {
			if game.Board[i][j] != newBoard[i][j] {
				if game.Board[i][j] != Empty {
					return errors.New("ЧИТЕР!! Не затирай ходы!")
				}
				diffs++
			}
		}
	}
	if diffs > 1 {
		return errors.New("ЧИТЕР!! Ходи один раз!")
	} else if diffs == 0 {
		return errors.New("ЗАБЫЛ СХОДИТЬ")
	}
	return nil
}

func (s *GameService) IsGameOver(id string) (bool, error) {
	game, err := s.repo.GetGame(id)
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
