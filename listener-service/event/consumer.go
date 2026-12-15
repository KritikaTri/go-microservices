package event

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Payload struct {
	Name string `json:"name"`
	Data string `json:"data"`
}

type Consumer struct {
	connection *amqp.Connection
	loggerURL  string
	client     *http.Client
}

func NewConsumer(connection *amqp.Connection, loggerURL string) *Consumer {
	return &Consumer{connection: connection, loggerURL: loggerURL, client: &http.Client{Timeout: 10 * time.Second}}
}

func (consumer *Consumer) Listen(topics []string) error {
	channel, err := consumer.connection.Channel()
	if err != nil {
		return err
	}
	defer channel.Close()

	if err := channel.ExchangeDeclare("logs_topic", "topic", true, false, false, false, nil); err != nil {
		return err
	}
	queue, err := channel.QueueDeclare("logs", true, false, false, false, nil)
	if err != nil {
		return err
	}
	for _, topic := range topics {
		if err := channel.QueueBind(queue.Name, topic, "logs_topic", false, nil); err != nil {
			return err
		}
	}
	if err := channel.Qos(1, 0, false); err != nil {
		return err
	}
	messages, err := channel.Consume(queue.Name, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	for message := range messages {
		var payload Payload
		if err := json.Unmarshal(message.Body, &payload); err != nil {
			if err := message.Reject(false); err != nil {
				return err
			}
			continue
		}
		if err := consumer.logEvent(payload); err != nil {
			return err
		}
		if err := message.Ack(false); err != nil {
			return err
		}
	}
	return fmt.Errorf("rabbitmq delivery channel closed")
}

func (consumer *Consumer) logEvent(payload Payload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	response, err := consumer.client.Post(consumer.loggerURL, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		return fmt.Errorf("logger service returned status %d", response.StatusCode)
	}
	return nil
}
