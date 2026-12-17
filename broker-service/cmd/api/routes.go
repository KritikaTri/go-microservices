package main

import "net/http"

func (app *Config) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/", app.Broker)
	mux.HandleFunc("/handle", app.HandleSubmission)
	mux.HandleFunc("/log-grpc", func(w http.ResponseWriter, r *http.Request) {
		var payload LogPayload
		if err := app.readJSON(w, r, &payload); err != nil {
			app.errorJSON(w, err)
			return
		}
		app.logViaGRPC(w, payload)
	})

	return mux
}
