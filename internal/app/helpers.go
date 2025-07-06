package application

import (
	"encoding/json"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, p any) error {
	return json.NewEncoder(w).Encode(p)
}
