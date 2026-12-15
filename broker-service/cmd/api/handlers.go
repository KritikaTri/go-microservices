package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
)

type RequestPayload struct {
	Action string      `json:"action"`
	Auth   AuthPayload `json:"auth,omitempty"`
	Log    LogPayload  `json:"log,omitempty"`
	Mail   MailPayload `json:"mail,omitempty"`
}

type AuthPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LogPayload struct {
	Name string `json:"name"`
	Data string `json:"data"`
}

type MailPayload struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

type jsonResponse struct {
	Error   bool        `json:"error"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func (app *Config) Broker(w http.ResponseWriter, r *http.Request) {
	payload := jsonResponse{
		Error:   false,
		Message: "Broker service is running",
	}
	app.writeJSON(w, http.StatusOK, payload)
}

func (app *Config) HandleSubmission(w http.ResponseWriter, r *http.Request) {
	var requestPayload RequestPayload

	err := app.readJSON(w, r, &requestPayload)
	if err != nil {
		app.errorJSON(w, err)
		return
	}

	switch requestPayload.Action {
	case "auth":
		app.authenticate(w, requestPayload.Auth)
	case "log":
		app.logItem(w, requestPayload.Log)
	case "mail":
		app.sendMail(w, requestPayload.Mail)
	default:
		app.errorJSON(w, errors.New("unknown action"))
	}
}

func (app *Config) authenticate(w http.ResponseWriter, a AuthPayload) {
	response, err := app.postService("http://authentication-service/authenticate", a)
	if err != nil {
		app.errorJSON(w, err, http.StatusBadGateway)
		return
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusUnauthorized {
		app.errorJSON(w, errors.New("invalid credentials"), http.StatusUnauthorized)
		return
	}
	if response.StatusCode != http.StatusAccepted {
		app.errorJSON(w, errors.New("error calling auth service"), http.StatusBadGateway)
		return
	}

	var servicePayload jsonResponse
	if err := json.NewDecoder(response.Body).Decode(&servicePayload); err != nil || servicePayload.Error {
		app.errorJSON(w, errors.New("invalid auth service response"), http.StatusBadGateway)
		return
	}

	payload := jsonResponse{
		Error:   false,
		Message: "Authentication successful",
		Data:    servicePayload.Data,
	}
	app.writeJSON(w, http.StatusAccepted, payload)
}

func (app *Config) logItem(w http.ResponseWriter, l LogPayload) {
	response, err := app.postService("http://logger-service/log", l)
	if err != nil {
		app.errorJSON(w, err, http.StatusBadGateway)
		return
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusAccepted {
		app.errorJSON(w, errors.New("error calling logger service"), http.StatusBadGateway)
		return
	}

	payload := jsonResponse{
		Error:   false,
		Message: "Log entry created",
	}
	app.writeJSON(w, http.StatusAccepted, payload)
}

func (app *Config) postService(url string, payload interface{}) (*http.Response, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	return http.Post(url, "application/json", bytes.NewReader(data))
}

func (app *Config) sendMail(w http.ResponseWriter, m MailPayload) {
	payload := jsonResponse{
		Error:   false,
		Message: "Email sent successfully",
	}
	app.writeJSON(w, http.StatusAccepted, payload)
}
