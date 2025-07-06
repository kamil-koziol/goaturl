package application

import "net/http"

type HealthResponse struct {
	Status string `json:"status"`
}

func (app *Application) HandleGetHealth(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, HealthResponse{Status: "OK"}, http.StatusOK, nil)
}
