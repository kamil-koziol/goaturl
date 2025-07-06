package application

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Application struct {
	Config Config
}

func (app *Application) Routes() *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/health", app.HandleGetHealth)
	return r
}

func (app *Application) Run() error {
	r := app.Routes()
	return http.ListenAndServe(fmt.Sprintf(":%d", app.Config.Port), r)
}
