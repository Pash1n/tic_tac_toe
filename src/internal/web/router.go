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

func (rout *Router) ServeHTTP(out http.ResponseWriter, in *http.Request) {
	out.Header().Set("Content-Type", "application/json")
	switch {
	case in.URL.Path == "/games" && in.Method == http.MethodPost:
		rout.gameHandler.StartGame(out, in)
	case strings.HasPrefix(in.URL.Path, "/games/"):
		pathParts := strings.Split(in.URL.Path, "/")
		if len(pathParts) == 3 {
			switch in.Method {
			case http.MethodGet:
				rout.gameHandler.GetGame(out, in)
			case http.MethodPost:
				rout.gameHandler.UpdateGame(out, in)
			default:
				http.Error(out, `{"error": "Неверный метод"}`, http.StatusMethodNotAllowed)
			}
		} else {
			http.Error(out, `{"error": "Неверный путь"}`, http.StatusNotFound)
		}

	default:
		http.Error(out, `{"Только методы GET и POST"}`, http.StatusNotFound)
	}
}
