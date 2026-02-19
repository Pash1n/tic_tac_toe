package datasource

import (
	"errors"
	"src/internal/domain"
	"sync"
)

type GameStorage struct {
	mu    sync.Mutex
	games map[string]GameData
}

func NewStorage() *GameStorage {
	return &GameStorage{
		games: make(map[string]GameData),
	}
}

func (gs *GameStorage) SaveGame(g domain.Game) {
	gs.mu.Lock()
	defer gs.mu.Unlock()
	data := ToData(g)
	gs.games[g.ID] = data
}

func (gs *GameStorage) FindByID(id string) (domain.Game, error) {
	gs.mu.Lock()
	defer gs.mu.Unlock()
	data, exist := gs.games[id]
	if !exist {
		return domain.Game{}, errors.New("Нет игры с таким ID")
	}
	return ToDomain(data), nil
}

func NewRepository(storage *GameStorage) domain.Repository { // вместо анонимной
	return storage
}
