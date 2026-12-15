package main

import (
	"encoding/json"
	"errors"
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

func TestLogEventViaRabbit(t *testing.T) {
	for _, publishError := range []error{nil, errors.New("queue unavailable")} {
		app := Config{publishEvent: func(data []byte) error {
			var payload LogPayload
			if err := json.Unmarshal(data, &payload); err != nil || payload.Name != "test" || payload.Data != "entry" {
				t.Errorf("unexpected payload: %+v, %v", payload, err)
			}
			return publishError
		}}
		request := httptest.NewRequest(http.MethodPost, "/handle", strings.NewReader(`{"action":"event","log":{"name":"test","data":"entry"}}`))
		response := httptest.NewRecorder()
		app.HandleSubmission(response, request)
		wantStatus := http.StatusAccepted
		if publishError != nil {
			wantStatus = http.StatusBadGateway
		}
		if response.Code != wantStatus {
			t.Errorf("got status %d, want %d", response.Code, wantStatus)
		}
	}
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
		{"mail", `{"action":"mail","mail":{"to":"recipient@example.test"}}`, "http://mailer-service/send", http.StatusAccepted, `{"error":false}`, http.StatusAccepted},
		{"mail failure", `{"action":"mail"}`, "http://mailer-service/send", http.StatusBadGateway, `{"error":true}`, http.StatusBadGateway},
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

func TestLogViaRPC(t *testing.T) {
	for _, rpcError := range []error{nil, errors.New("logger unavailable")} {
		app := Config{logRPC: func(payload LogPayload) (string, error) {
			if payload.Name != "test" || payload.Data != "entry" {
				t.Errorf("unexpected payload: %+v", payload)
			}
			return "Processed payload via RPC:test", rpcError
		}}
		request := httptest.NewRequest(http.MethodPost, "/handle", strings.NewReader(`{"action":"log","log":{"name":"test","data":"entry"}}`))
		response := httptest.NewRecorder()
		app.HandleSubmission(response, request)
		wantStatus := http.StatusAccepted
		if rpcError != nil {
			wantStatus = http.StatusBadGateway
		}
		if response.Code != wantStatus {
			t.Errorf("got status %d, want %d", response.Code, wantStatus)
		}
	}
}
