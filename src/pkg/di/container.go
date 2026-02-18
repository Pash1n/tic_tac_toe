package di

import (
	"log"
	"net/http"
	"src/internal/datasource"
	"src/internal/domain"
	"src/internal/web"

	"go.uber.org/fx"
)

var Container = fx.Options(
	fx.Provide(
    datasource.NewStorage,
    datasource.NewRepository,
    fx.Annotate(domain.NewGameService, fx.As(new(domain.GameService)),
    ),
    web.NewGameHandler,
    web.NewRouter,
),

	fx.Invoke(StartServer),
)

func StartServer(router *web.Router) {
	log.Println("Сервер запущен на :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}
