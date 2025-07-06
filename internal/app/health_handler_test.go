package application

import (
	"net/http"
	"testing"
)

func TestHandleGetHealth(t *testing.T) {
	_, appURL := createTestApplication(t)

	resp, err := http.Get(appURL + "/health")
	if err != nil {
		t.Fatalf("%s", err)
	}

	healthResp := HealthResponse{}
	err = ReadJSON(resp.Body, &healthResp)
	if err != nil {
		t.Fatalf("%s", err)
	}

	if healthResp.Status != "OK" {
		t.Errorf("should be OK")
	}
}
