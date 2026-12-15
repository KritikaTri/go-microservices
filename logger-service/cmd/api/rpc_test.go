package main

import (
	"errors"
	"logger/data"
	"testing"
)

func TestLogInfo(t *testing.T) {
	for _, insertError := range []error{nil, errors.New("database unavailable")} {
		server := RPCServer{insert: func(entry data.LogEntry) error {
			if entry.Name != "test" || entry.Data != "entry" {
				t.Errorf("unexpected entry: %+v", entry)
			}
			return insertError
		}}
		var response string
		err := server.LogInfo(RPCPayload{Name: "test", Data: "entry"}, &response)
		if (err == nil) != (insertError == nil) {
			t.Errorf("unexpected error: %v", err)
		}
		if err == nil && response != "Processed payload via RPC:test" {
			t.Errorf("unexpected response: %q", response)
		}
	}
}
