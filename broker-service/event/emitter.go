package event

import (
	"context"
	"errors"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func Publish(data []byte) error {
	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@rabbitmq:5672/"
	}
	connection, err := amqp.Dial(rabbitURL)
	if err != nil {
		return err
	}
	defer connection.Close()
	channel, err := connection.Channel()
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
	if err := channel.QueueBind(queue.Name, "log.INFO", "logs_topic", false, nil); err != nil {
		return err
	}
	if err := channel.Confirm(false); err != nil {
		return err
	}
	confirmations := channel.NotifyPublish(make(chan amqp.Confirmation, 1))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := channel.PublishWithContext(ctx, "logs_topic", "log.INFO", false, false, amqp.Publishing{
		ContentType: "application/json", DeliveryMode: amqp.Persistent, Body: data,
	}); err != nil {
		return err
	}
	select {
	case confirmation, ok := <-confirmations:
		if !ok || !confirmation.Ack {
			return errors.New("rabbitmq did not confirm the event")
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
