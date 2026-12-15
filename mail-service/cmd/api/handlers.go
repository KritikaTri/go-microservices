package main

import (
	"encoding/json"
	"net/http"
)

type Message struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

func (app *Config) SendMail(writer http.ResponseWriter, request *http.Request) {
	var message Message
	request.Body = http.MaxBytesReader(writer, request.Body, 1048576)
	if err := json.NewDecoder(request.Body).Decode(&message); err != nil {
		http.Error(writer, "invalid request", http.StatusBadRequest)
		return
	}
	if err := app.sendMail(message); err != nil {
		http.Error(writer, "error sending mail", http.StatusBadGateway)
		return
	}
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusAccepted)
	json.NewEncoder(writer).Encode(map[string]interface{}{"error": false, "message": "sent to " + message.To})
}
