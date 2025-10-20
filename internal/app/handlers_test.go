package application

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kamil-koziol/goaturl/internal/model"
	"github.com/stretchr/testify/require"
)

func TestHandleGetHealth(t *testing.T) {
	_, appURL := createTestApplication(t)

	resp, err := http.Get(appURL + "/health")
	require.NoError(t, err)
	require.Equal(t, resp.StatusCode, 200)

	healthResp, err := ReadJSON[HealthResponse](resp.Body)
	require.NoError(t, err)
	require.Equal(t, healthResp.Status, "OK")
}

func TestHandleCreateURL(t *testing.T) {
	_, appURL := createTestApplication(t)

	payload := CreateUrlRequest{
		Target: "https://google.com",
	}

	b, err := json.Marshal(payload)
	require.NoError(t, err)

	resp, err := http.Post(appURL+"/urls", "application/json", bytes.NewBuffer(b))
	require.NoError(t, err)
	require.Equal(t, resp.StatusCode, 201)

	url, err := ReadJSON[model.URL](resp.Body)
	require.NoError(t, err)
	require.Equal(t, url.Target, payload.Target)
}
