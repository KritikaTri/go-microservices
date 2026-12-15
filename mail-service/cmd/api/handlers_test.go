package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendMail(t *testing.T) {
	for _, sendError := range []error{nil, errors.New("smtp unavailable")} {
		app := Config{sendMail: func(message Message) error {
			if message.To != "recipient@example.test" || message.Subject != "Subject" {
				t.Errorf("unexpected message: %+v", message)
			}
			return sendError
		}}
		request := httptest.NewRequest(http.MethodPost, "/send", strings.NewReader(`{"to":"recipient@example.test","subject":"Subject","message":"Hello"}`))
		response := httptest.NewRecorder()
		app.SendMail(response, request)
		wantStatus := http.StatusAccepted
		if sendError != nil {
			wantStatus = http.StatusBadGateway
		}
		if response.Code != wantStatus {
			t.Errorf("got status %d, want %d", response.Code, wantStatus)
		}
	}
}
