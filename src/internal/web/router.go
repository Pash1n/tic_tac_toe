package web

import (
	"log"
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
	log.Printf("Получен запрос: %s %s", req.Method, req.URL.Path)
	w.Header().Set("Content-Type", "application/json")

	switch {
	case req.URL.Path == "/games" && req.Method == http.MethodPost:
		log.Println("Маршрут: Создание игры")
		r.gameHandler.CreateGame(w, req)

	case strings.HasPrefix(req.URL.Path, "/games/"):
		log.Println("Маршрут: Работа с конкретной игрой")
		pathParts := strings.Split(req.URL.Path, "/")
		log.Printf("Части пути: %v", pathParts)

		if len(pathParts) == 3 {
			switch req.Method {
			case http.MethodGet:
				log.Println("Метод: GET - получение игры")
				r.gameHandler.GetGame(w, req)
			case http.MethodPost:
				log.Println("Метод: POST - обновление игры")
				r.gameHandler.UpdateGame(w, req)
			default:
				log.Printf("Метод не поддерживается: %s", req.Method)
				http.Error(w, `{"error": "Метод не поддерживается"}`, http.StatusMethodNotAllowed)
			}
		} else {
			log.Printf("Неверный путь: %s", req.URL.Path)
			http.Error(w, `{"error": "Неверный путь"}`, http.StatusNotFound)
		}

	default:
		log.Printf("Путь не найден: %s", req.URL.Path)
		http.Error(w, `{"error": "Не найдено"}`, http.StatusNotFound)
	}
}
