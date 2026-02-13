package web

import (
	"encoding/json"
	"net/http"
	"src/internal/domain"
	"strings"
)

type GameHandler struct {
	service domain.GameService
}

func NewGameHandler(service domain.GameService) *GameHandler {
	return &GameHandler{
		service: service,
	}
}

func (gh *GameHandler) UpdateGame(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Нельзя использовать этот метод", http.StatusMethodNotAllowed)
		return
	}
	path := strings.Split(r.URL.Path, "/")
	if len(path) != 3 {
		http.Error(w, "Неверный путь", http.StatusBadRequest)
		return
	}
	gameID := path[2]
	var req GameRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
	}
	err = gh.service.ValidateBoard(gameID, req.Board)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	_, _, err = gh.service.GetNextMove(gameID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	game, err := gh.service.GetGame(gameID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	response := ToGameResponse(&game)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
