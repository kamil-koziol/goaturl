package application

import (
	"net"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/kamil-koziol/goaturl/internal/services"
)

type Application struct {
	Config   Config
	Services services.Services
}

func (app *Application) Routes() *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/health", app.HandleGetHealth)
	r.Post("/urls", app.HandleCreateURL)
	r.Get("/{source}", app.HandleGetURL)
	return r
}

func (app *Application) Run(listener net.Listener) error {
	r := app.Routes()

	return http.Serve(listener, r)
}
