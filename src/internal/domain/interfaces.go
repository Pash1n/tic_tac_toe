package domain

type GameService interface {
    GetNextMove(id string) (row int, col int, err error)
    ValidateBoard(game Game, newBoard Board) error
    IsGameOver(id string) (bool, error)
    CreateGame() string
    GetGame(id string) (Game, error)
    UpdateBoard(id string, newBoard Board) (Game, error)
}

type Repository interface {
	SaveGame(Game)
	GetGame(string) (Game, error)
}
