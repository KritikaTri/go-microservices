package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/rpc"
	"time"

	"broker/logs"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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
		app.logItemViaRPC(w, requestPayload.Log)
	case "event":
		app.logEventViaRabbit(w, requestPayload.Log)
	case "grpc":
		app.logViaGRPC(w, requestPayload.Log)
	case "mail":
		app.sendMail(w, requestPayload.Mail)
	default:
		app.errorJSON(w, errors.New("unknown action"))
	}
}

func (app *Config) logViaGRPC(w http.ResponseWriter, payload LogPayload) {
	connection, err := grpc.DialContext(context.Background(), "logger-service:50001", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock(), grpc.WithTimeout(10*time.Second))
	if err != nil {
		app.errorJSON(w, err, http.StatusBadGateway)
		return
	}
	defer connection.Close()
	client := logs.NewLogServiceClient(connection)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	response, err := client.WriteLog(ctx, &logs.LogRequest{LogEntry: &logs.Log{Name: payload.Name, Data: payload.Data}})
	if err != nil {
		app.errorJSON(w, err, http.StatusBadGateway)
		return
	}
	app.writeJSON(w, http.StatusAccepted, jsonResponse{Message: response.GetResult()})
}

func (app *Config) logItemViaRPC(w http.ResponseWriter, payload LogPayload) {
	result, err := app.logRPC(payload)
	if err != nil {
		app.errorJSON(w, err, http.StatusBadGateway)
		return
	}
	app.writeJSON(w, http.StatusAccepted, jsonResponse{Message: result})
}

func logViaRPC(payload LogPayload) (string, error) {
	connection, err := net.DialTimeout("tcp", "logger-service:5001", 10*time.Second)
	if err != nil {
		return "", err
	}
	if err := connection.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		connection.Close()
		return "", err
	}
	client := rpc.NewClient(connection)
	defer client.Close()
	var result string
	if err := client.Call("RPCServer.LogInfo", payload, &result); err != nil {
		return "", err
	}
	return result, nil
}

func (app *Config) logEventViaRabbit(w http.ResponseWriter, payload LogPayload) {
	data, err := json.Marshal(payload)
	if err == nil {
		err = app.publishEvent(data)
	}
	if err != nil {
		app.errorJSON(w, err, http.StatusBadGateway)
		return
	}
	app.writeJSON(w, http.StatusAccepted, jsonResponse{Message: "logged via RabbitMQ"})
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
	response, err := app.postService("http://mailer-service/send", m)
	if err != nil {
		app.errorJSON(w, err, http.StatusBadGateway)
		return
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		app.errorJSON(w, errors.New("error calling mail service"), http.StatusBadGateway)
		return
	}
	payload := jsonResponse{
		Error:   false,
		Message: "Message sent to " + m.To,
	}
	app.writeJSON(w, http.StatusAccepted, payload)
}
