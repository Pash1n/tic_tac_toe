package datasource

import (
	"errors"
	"src/internal/domain"
	"sync"
)

type GameStorage struct {
	mu    sync.Mutex
	games map[string]domain.Game
}

func NewStorage() *GameStorage {
	return &GameStorage{
		games: make(map[string]domain.Game),
	}
}

func NewRepository(storage *GameStorage) domain.Repository {
	return storage
}

func (gs *GameStorage) SaveGame(g domain.Game) {
	gs.mu.Lock()
	defer gs.mu.Unlock()
	gs.games[g.ID] = g
}

func (gs *GameStorage) GetGame(id string) (domain.Game, error) {
	gs.mu.Lock()
	defer gs.mu.Unlock()
	game, exist := gs.games[id]
	if !exist {
		return domain.Game{}, errors.New("Нет игры с таким ID")
	}
	return game, nil

}
