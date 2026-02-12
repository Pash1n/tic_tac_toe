package datasource

import (
	"errors"
	"src/internal/domain"
	"sync"
)

type GameEntity struct {
	ID string
	Board [3][3]int
	Turn int
}

type GameStorage struct {
	mu sync.Mutex
	games map[string]GameEntity

}

type gameRepo struct {
	storage *GameStorage
}

func NewRepo(storage *GameStorage) *gameRepo {
	return &gameRepo{
		storage: storage,
	}
}

func NewStorage() *GameStorage {
	return &GameStorage{
		games: make(map[string]GameEntity), 
	}
}

func (gr *gameRepo) SaveGame(g domain.Game) {
	gr.storage.mu.Lock()
	defer gr.storage.mu.Unlock()
	entity := GameEntity {
		ID: g.ID,
		Board: [3][3]int(g.Board),
		Turn: g.Turn,
	}
	gr.storage.games[g.ID] = entity
}

func (gr *gameRepo) GetGame(id string) (*domain.Game, error) {
	gr.storage.mu.Lock()
	defer gr.storage.mu.Unlock()
	game, exist := gr.storage.games[id]
	if !exist {
		return nil, errors.New("Такой игры нет")
	}
	return &domain.Game{
		ID: game.ID,
		Board: domain.Board(game.Board),
		Turn: game.Turn,
	}, nil

}