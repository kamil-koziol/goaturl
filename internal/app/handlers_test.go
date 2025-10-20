package application

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kamil-koziol/goaturl/internal/model"
)

func TestHandleGetHealth(t *testing.T) {
	_, appURL := createTestApplication(t)

	resp, err := http.Get(appURL + "/health")
	if err != nil {
		t.Fatalf("%s", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatal("should be %d is %d", http.StatusOK, resp.StatusCode)
	}

	healthResp, err := ReadJSON[HealthResponse](resp.Body)
	if err != nil {
		t.Fatalf("%s", err)
	}

	if healthResp.Status != "OK" {
		t.Errorf("should be OK")
	}
}

func TestHandleCreateURL(t *testing.T) {
	_, appURL := createTestApplication(t)

	return json.NewEncoder(w).Encode(payload)
	resp, err := http.Post(appURL+"/urls", "application/json", payload)
	if err != nil {
		t.Fatalf("%s", err)
	}

	healthResp, err := ReadJSON[HealthResponse](resp.Body)
	if err != nil {
		t.Fatalf("%s", err)
	}

	if healthResp.Status != "OK" {
		t.Errorf("should be OK")
	}
}
