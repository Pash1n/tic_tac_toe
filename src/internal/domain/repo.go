package domain

type GameRepo interface {
	SaveGame(Game)
	GetGame(string) (*Game, error)
}