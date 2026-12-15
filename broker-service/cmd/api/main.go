package main

import (
	"broker/event"
	"fmt"
	"log"
	"net/http"
)

const webPort = "80"

type Config struct {
	publishEvent func([]byte) error
	logRPC       func(LogPayload) (string, error)
}

func main() {
	app := Config{publishEvent: event.Publish, logRPC: logViaRPC}

	log.Printf("Starting broker service on port %s", webPort)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", webPort),
		Handler: app.routes(),
	}

	err := srv.ListenAndServe()
	if err != nil {
		log.Panic(err)
	}
}
