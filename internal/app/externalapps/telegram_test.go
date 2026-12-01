package externalapps

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type telegramTransport func(*http.Request) (*http.Response, error)

func (f telegramTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTelegramRequestKeepsRejectionReason(t *testing.T) {
	manager := &Manager{httpClient: &http.Client{Transport: telegramTransport(func(*http.Request) (*http.Response, error) {
		body := `{"ok":false,"error_code":400,"description":"Bad Request: bad webhook: Failed to resolve host"}`
		return &http.Response{StatusCode: http.StatusBadRequest, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	err := manager.telegramRequest(context.Background(), "123:secret-token", "setWebhook", nil, &struct{}{})
	if err == nil || !strings.Contains(err.Error(), "Failed to resolve host") || strings.Contains(err.Error(), "secret-token") {
		t.Fatalf("unexpected error: %v", err)
	}
}
