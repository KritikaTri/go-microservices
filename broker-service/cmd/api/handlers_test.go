package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (roundTrip roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTrip(request)
}

func TestHandleSubmission(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		serviceURL string
		status     int
		response   string
		wantStatus int
	}{
		{"authentication", `{"action":"auth","auth":{"email":"user@example.com","password":"secret"}}`, "http://authentication-service/authenticate", http.StatusAccepted, `{"error":false,"data":{"email":"user@example.com"}}`, http.StatusAccepted},
		{"invalid credentials", `{"action":"auth"}`, "http://authentication-service/authenticate", http.StatusUnauthorized, `{"error":true}`, http.StatusUnauthorized},
		{"logging", `{"action":"log","log":{"name":"test","data":"entry"}}`, "http://logger-service/log", http.StatusAccepted, `{"error":false}`, http.StatusAccepted},
		{"logger failure", `{"action":"log"}`, "http://logger-service/log", http.StatusInternalServerError, `{"error":true}`, http.StatusBadGateway},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			previousTransport := http.DefaultTransport
			http.DefaultTransport = roundTripFunc(func(request *http.Request) (*http.Response, error) {
				if request.URL.String() != test.serviceURL || request.Method != http.MethodPost {
					t.Errorf("unexpected request: %s %s", request.Method, request.URL)
				}
				return &http.Response{StatusCode: test.status, Body: io.NopCloser(strings.NewReader(test.response)), Header: make(http.Header)}, nil
			})
			t.Cleanup(func() { http.DefaultTransport = previousTransport })

			request := httptest.NewRequest(http.MethodPost, "/handle", strings.NewReader(test.body))
			response := httptest.NewRecorder()
			(&Config{}).HandleSubmission(response, request)
			if response.Code != test.wantStatus {
				t.Errorf("got status %d, want %d: %s", response.Code, test.wantStatus, response.Body.String())
			}
		})
	}
}