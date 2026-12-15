package event

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLogEvent(t *testing.T) {
	for _, status := range []int{http.StatusAccepted, http.StatusInternalServerError} {
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			var payload Payload
			if err := json.NewDecoder(request.Body).Decode(&payload); err != nil || payload.Name != "test" || payload.Data != "entry" {
				t.Errorf("unexpected payload: %+v, %v", payload, err)
			}
			writer.WriteHeader(status)
		}))
		consumer := NewConsumer(nil, server.URL)
		err := consumer.logEvent(Payload{Name: "test", Data: "entry"})
		server.Close()
		if (err == nil) != (status == http.StatusAccepted) {
			t.Errorf("status %d: unexpected error %v", status, err)
		}
	}
}
