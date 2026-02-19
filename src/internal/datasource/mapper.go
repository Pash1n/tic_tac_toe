package datasource

import "src/internal/domain"

func ToDomain(data GameData) domain.Game {
	return domain.Game{
		ID:    data.ID,
		Board: data.Board,
		Turn:  data.Turn,
	}
}

func ToData(game domain.Game) GameData {
	return GameData{
		ID:    game.ID,
		Board: game.Board,
		Turn:  game.Turn,
	}
}
