package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthCheckHandler(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		wantBody   string
		wantStatus int
	}{
		{name: "GET returns success", method: http.MethodGet, wantBody: "success", wantStatus: http.StatusOK},
		{name: "HEAD returns 200", method: http.MethodHead, wantBody: "", wantStatus: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, HealthCheckPath, nil)
			rec := httptest.NewRecorder()

			healthCheckHandler(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.method == http.MethodGet && rec.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}
