package main

import (
	"listener/event"
	"log"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@rabbitmq:5672/"
	}
	loggerURL := os.Getenv("LOGGER_URL")
	if loggerURL == "" {
		loggerURL = "http://logger-service/log"
	}
	for {
		connection, err := amqp.Dial(rabbitURL)
		if err == nil {
			consumer := event.NewConsumer(connection, loggerURL)
			err = consumer.Listen([]string{"log.INFO", "log.WARNING", "log.ERROR"})
			connection.Close()
		}
		log.Printf("Listener unavailable: %v", err)
		time.Sleep(2 * time.Second)
	}
}
