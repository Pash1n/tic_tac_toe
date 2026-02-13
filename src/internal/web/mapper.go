package web

import "src/internal/domain"

func ToGameResponse(game *domain.Game) GameResponse {
	winner := 0
	isOver := false
	grade := domain.Evaluate(game.Board)
	if grade == 10 || grade == -10 {
		isOver = true
		if grade == 10 {
			winner = 1
		} else {
			winner = -1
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
