package main

import (
	"authentication/data"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type RequestPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type jsonResponse struct {
	Error   bool        `json:"error"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func (app *Config) Authenticate(w http.ResponseWriter, r *http.Request) {
	var requestPayload RequestPayload

	err := app.readJSON(w, r, &requestPayload)
	if err != nil {
		app.errorJSON(w, err)
		return
	}

	// Validate user
	user, err := app.validateUser(requestPayload.Email, requestPayload.Password)
	if err != nil {
		app.errorJSON(w, errors.New("invalid credentials"), http.StatusUnauthorized)
		return
	}
	if err := app.logAuthentication(user.Email); err != nil {
		app.errorJSON(w, err, http.StatusBadGateway)
		return
	}

	payload := jsonResponse{
		Error:   false,
		Message: "User authenticated successfully",
		Data: map[string]interface{}{
			"id":    user.ID,
			"email": user.Email,
		},
	}

	app.writeJSON(w, http.StatusAccepted, payload)
}

func (app *Config) validateUser(email, password string) (*data.User, error) {
	user := &data.User{
		Email: email,
	}

	err := user.GetByEmail(app.DB)
	if err != nil {
		return nil, err
	}
	if !user.PasswordMatches(password) {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}

func (app *Config) logAuthentication(email string) error {
	entry := struct {
		Name string `json:"name"`
		Data string `json:"data"`
	}{Name: "authentication", Data: fmt.Sprintf("%s logged in", email)}
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	response, err := http.Post("http://logger-service/log", "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		return errors.New("error calling logger service")
	}
	return nil
}
