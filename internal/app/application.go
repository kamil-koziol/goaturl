package application

import (
	"net"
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

func (app *Application) Run(listener net.Listener) error {
	r := app.Routes()

	return http.Serve(listener, r)
}
