package application

import "net/http"

type HealthResponse struct {
	Status string `json:"status"`
}

func (app *Application) HandleGetHealth(w http.ResponseWriter, r *http.Request) {
	_ = WriteJSON(w, HealthResponse{Status: "OK"}, http.StatusOK, nil)
}
