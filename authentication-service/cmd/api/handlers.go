package main

import (
	"authentication/data"
	"encoding/json"
	"errors"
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

	// In a real application, verify password hash
	// For now, accept if email matches
	err := user.GetByEmail(app.DB)
	if err != nil {
		return nil, err
	}

	return user, nil
}
