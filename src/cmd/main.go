package main

import (
	"log"
	"net/http"
	"src/internal/datasource"
	"src/internal/domain"
	"src/internal/web"
)

func main() {
	storage := datasource.NewStorage()
	service := domain.NewGameService(storage)
	handler := web.NewGameHandler(service)

	// Роутинг
	http.HandleFunc("/game/", handler.UpdateGame)

	log.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
