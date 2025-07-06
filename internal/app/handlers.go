package application

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"
	"github.com/kamil-koziol/goaturl/internal/model"
	"github.com/kamil-koziol/goaturl/internal/services"
	"github.com/kamil-koziol/goaturl/internal/store"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func (app *Application) HandleGetHealth(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, HealthResponse{Status: "OK"}, http.StatusOK, nil)
}

type CreateUrlRequest struct {
	Target string  `json:"target"`
	Source *string `json:"source"`
}

func (app *Application) HandleCreateURL(w http.ResponseWriter, r *http.Request) {
	body, err := ReadJSON[CreateUrlRequest](r.Body)
	if err != nil {
		app.badRequestErrorResponse(w, err)
		return
	}

	ctx := r.Context()

	// Validate
	_, err = url.Parse(body.Target)
	if err != nil {
		app.badRequestErrorResponse(w, err)
		return
	}

	urlModel := &model.URL{
		Target: body.Target,
	}

	if body.Source != nil {
		urlModel.Source = *body.Source
	}

	err = app.Services.URL.Create(ctx, urlModel)
	if err != nil {
		app.internalServerErrrorResponse(w, err)
		return
	}

	app.writeJSON(w, urlModel, http.StatusCreated, nil)
}

func (app *Application) HandleGetURL(w http.ResponseWriter, r *http.Request) {
	source := chi.URLParam(r, "source")
	if len(source) != services.MAX_LINK_LEN {
		app.badRequestErrorResponse(w, fmt.Errorf("length must be equal to %d", services.MAX_LINK_LEN))
		return
	}

	ctx := r.Context()
	url, err := app.Services.URL.Get(ctx, source)
	if err != nil {
		if errors.Is(err, store.ResourceNotFound) {
			app.notFoundErrorResponse(w, fmt.Errorf("not found: %w", err))
			return
		}

		app.internalServerErrrorResponse(w, err)
		return
	}

	http.Redirect(w, r, url.Target, http.StatusMovedPermanently)
}
