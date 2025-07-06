package application

import (
	"encoding/json"
	"io"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, p any) error {
	return json.NewEncoder(w).Encode(p)
}

func ReadJSON(b io.Reader, p any) error {
	return json.NewDecoder(b).Decode(p)
}
