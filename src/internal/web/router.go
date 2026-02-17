package web

import (
	"net/http"
	"strings"
)

type Router struct {
	gameHandler *GameHandler
}

func NewRouter(gameHandler *GameHandler) *Router {
	return &Router{
		gameHandler: gameHandler,
	}
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch {
	case req.URL.Path == "/games" && req.Method == http.MethodPost:
		r.gameHandler.CreateGame(w, req)
	case strings.HasPrefix(req.URL.Path, "/games/"):
		pathParts := strings.Split(req.URL.Path, "/")
		if len(pathParts) == 3 {
			switch req.Method {
			case http.MethodGet:
				r.gameHandler.GetGame(w, req)
			case http.MethodPost:
				r.gameHandler.UpdateGame(w, req)
			default:
				http.Error(w, `{"error": "Неверный метод"}`, http.StatusMethodNotAllowed)
			}
		} else {
			http.Error(w, `{"error": "Неверный путь"}`, http.StatusNotFound)
		}

	default:
		http.Error(w, `{"error": "Не найдено"}`, http.StatusNotFound)
	}
}
