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

func (gh *GameHandler) StartGame(w http.ResponseWriter, r *http.Request) {
	gameID := gh.service.CreateGame()
	game, err := gh.service.GetGame(gameID)
	if err != nil {
		http.Error(w, `{"error:" "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	response := ToGameResponse(&game)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (gh *GameHandler) GetGame(out http.ResponseWriter, in *http.Request) {
	path := strings.Split(in.URL.Path, "/")
	if len(path) != 3 {
		http.Error(out, "error: Неверный путь", http.StatusBadRequest)
		return
	}
	gameID := path[2]
	game, err := gh.service.GetGame(gameID)
	if err != nil {
		http.Error(out, err.Error(), http.StatusNotFound)
		return
	}
	response := ToGameResponse(&game)
	out.Header().Set("Content-Type", "application/json")
	json.NewEncoder(out).Encode(response)
}

func (gh *GameHandler) UpdateGame(out http.ResponseWriter, in *http.Request) {
	path := strings.Split(in.URL.Path, "/")
	if len(path) != 3 {
		http.Error(out, `{"error:" "Неверный путь"}`, http.StatusBadRequest)
		return
	}
	gameID := path[2]
	var req GameRequest
	err := json.NewDecoder(in.Body).Decode(&req)
	if err != nil {
		http.Error(out, `{"error": "Неверный JSON"}`, http.StatusBadRequest)
		return
	}
	game, err := gh.service.GetGame(gameID)
	if err != nil {
		http.Error(out, `{"error": "`+err.Error()+`"}`, http.StatusNotFound)
		return
	}
	isOver, err := gh.service.IsGameOver(gameID)
	if err != nil {
		http.Error(out, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	if isOver {
		http.Error(out, `{"error": "Игра уже закончена"}`, http.StatusBadRequest)
		return
	}
	err = gh.service.ValidateBoard(game, req.Board)
	if err != nil {
		http.Error(out, `{"error": "`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	playerMove := playerStep(game.Board, req.Board)

	if playerMove != game.Turn {
		http.Error(out, `{"error": "Сейчас ваш ход, используйте 1"}`, http.StatusBadRequest)
		return
	}

	game, err = gh.service.UpdateBoard(gameID, req.Board)
	if err != nil {
		http.Error(out, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	isOver, _ = gh.service.IsGameOver(gameID)
	if !isOver {
		row, col, err := gh.service.GetNextMove(gameID)
		if err != nil {
			http.Error(out, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
			return
		}
		newBoard := game.Board
		newBoard[row][col] = game.Turn

		game, err = gh.service.UpdateBoard(gameID, newBoard)
		if err != nil {
			http.Error(out, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
			return
		}
	}

	response := ToGameResponse(&game)
	out.WriteHeader(http.StatusOK)
	json.NewEncoder(out).Encode(response)
}

func playerStep(oldBoard, newBoard domain.Board) int {
	for i := range 3 {
		for j := range 3 {
			if oldBoard[i][j] != newBoard[i][j] {
				return newBoard[i][j]
			}
		}
	}
	return 0
}
