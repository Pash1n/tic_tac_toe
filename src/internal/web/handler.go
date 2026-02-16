package web

import (
	"encoding/json"
	"fmt"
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

func (gh *GameHandler) CreateGame(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	gameID := gh.service.CreateGame()

	game, err := gh.service.GetGame(gameID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := ToGameResponse(&game)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (gh *GameHandler) GetGame(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	path := strings.Split(r.URL.Path, "/")
	if len(path) != 3 {
		http.Error(w, "Неверный путь", http.StatusBadRequest)
		return
	}

	gameID := path[2]
	game, err := gh.service.GetGame(gameID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	response := ToGameResponse(&game)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (gh *GameHandler) UpdateGame(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Нельзя использовать этот метод"}`, http.StatusMethodNotAllowed)
		return
	}

	path := strings.Split(r.URL.Path, "/")
	if len(path) != 3 {
		http.Error(w, `{"error": "Неверный путь"}`, http.StatusBadRequest)
		return
	}

	gameID := path[2]
	var req GameRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, `{"error": "Неверный JSON"}`, http.StatusBadRequest)
		return
	}
	game, err := gh.service.GetGame(gameID)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusNotFound)
		return
	}
	isOver, winner, err := gh.service.IsGameOver(gameID)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	if isOver {
		http.Error(w, `{"error": "Игра уже закончена"}`, http.StatusBadRequest)
		return
	}
	err = gh.service.ValidateBoard(gameID, req.Board)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	var playerMove int
	for i := range 3 {
		for j := range 3 {
			if game.Board[i][j] != req.Board[i][j] {
				playerMove = req.Board[i][j]
				break
			}
		}
	}

	if playerMove != game.Turn {
		http.Error(w, `{"error": "Сейчас ваш ход, используйте 1"}`, http.StatusBadRequest)
		return
	}

	err = gh.service.UpdateBoard(gameID, req.Board)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	isOver, winner, _ = gh.service.IsGameOver(gameID)

	if !isOver {
		row, col, err := gh.service.GetNextMove(gameID)
		if err != nil {
			http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
			return
		}

		game, _ = gh.service.GetGame(gameID)

		newBoard := game.Board
		newBoard[row][col] = game.Turn

		err = gh.service.UpdateBoard(gameID, newBoard)
		if err != nil {
			http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
			return
		}
	} else {
		fmt.Printf("Игра окончена победитель: %d", winner)
	}

	game, err = gh.service.GetGame(gameID)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusNotFound)
		return
	}

	response := ToGameResponse(&game)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
