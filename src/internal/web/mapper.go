package web

import "src/internal/domain"

func ToGameResponse(game *domain.Game) GameResponse {
	winner := 0
	isOver := false
	grade := domain.Evaluate(game.Board)
	if grade == domain.MaxGrade || grade == domain.MinGrade {
		isOver = true
		if grade == domain.MaxGrade {
			winner = domain.X
		} else {
			winner = domain.O
		}
	} else if !domain.IsEmptyCells(game.Board) {
		isOver = true
	}
	return GameResponse{
		GameID: game.ID,
		Board:  game.Board,
		Turn:   game.Turn,
		Winner: winner,
		IsOver: isOver,
	}
}
