package application

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, payload any, status int, header http.Header) error {
	w.Header().Set("Content-Type", "application/json")
	if header != nil {
		// TODO: Support custom headers
	}
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(payload)
}

func ReadJSON[T any](b io.Reader) (*T, error) {
	var p T
	err := json.NewDecoder(b).Decode(&p)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (app *Application) writeJSON(w http.ResponseWriter, payload any, status int, header http.Header) {
	// TODO: try to handle this by gracefully closing connection
	_ = WriteJSON(w, payload, status, header)
}

type ErrorResponse struct {
	Status int `json:"status"`
	Error  any `json:"error"`
}

func (app *Application) errorResponse(w http.ResponseWriter, resp ErrorResponse) {
	_ = WriteJSON(w, resp, resp.Status, nil)
}

func (app *Application) internalServerErrrorResponse(w http.ResponseWriter, err error) {
	log.Printf("internal server error: %v", err)
	resp := ErrorResponse{
		Status: http.StatusInternalServerError,
		Error:  err,
	}
	app.errorResponse(w, resp)
}

func (app *Application) badRequestErrorResponse(w http.ResponseWriter, err error) {
	resp := ErrorResponse{
		Status: http.StatusBadRequest,
		Error:  err,
	}
	app.errorResponse(w, resp)
}

func (app *Application) notFoundErrorResponse(w http.ResponseWriter, err error) {
	resp := ErrorResponse{
		Status: http.StatusNotFound,
		Error:  err,
	}
	app.errorResponse(w, resp)
}
