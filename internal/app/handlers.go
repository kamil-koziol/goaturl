package application

import (
	"net/http"
	"net/url"

	"github.com/kamil-koziol/goaturl/internal/model"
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
