package brokers

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Broker struct {
	broker *amqp.Connection
	ctx    *context.Context
}

func NewBroker(broker *amqp.Connection, ctx *context.Context) Broker {
	return Broker{broker: broker, ctx: ctx}
}

func (b *Broker) Produce(message, channelName string) error {
	ch, err := b.broker.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()
	q, err := ch.QueueDeclare(
		channelName,
		false,
		false,
		false,
		false,
		nil)
	if err != nil {
		return err
	}
	err = ch.PublishWithContext(*b.ctx,
		"",
		q.Name,
		false,
		false,
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(message),
		})
	if err != nil {
		return err
	}
	return nil
}

func (b *Broker) Consume(channelName string) (*amqp.Channel, *amqp.Queue, error) {
	ch, err := b.broker.Channel()
	if err != nil {
		return nil, nil, err
	}
	q, err := ch.QueueDeclare(
		channelName,
		false,
		false,
		false,
		false,
		nil)
	if err != nil {
		return nil, nil, err
	}

	return ch, &q, nil
}
