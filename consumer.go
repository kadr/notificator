package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"notificator/brokers"

	amqp "github.com/rabbitmq/amqp091-go"
)

const channel string = "test"

func main() {
	connectionURL, exist := os.LookupEnv("BROKER_URL")
	if !exist {
		panic("BROKER_URL environment variable must be present")
	}
	rabbitConn, err := amqp.Dial(connectionURL)
	if err != nil {
		log.Panic("Failed to connect to RabbitMQ")
	}
	defer rabbitConn.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fmt.Println("Start consume")
	rabbit := brokers.NewBroker(rabbitConn, nil)
	ch, q, err := rabbit.Consume(channel)
	defer ch.Close()
	if err != nil {
		panic(err)
	}
	msgs, err := ch.ConsumeWithContext(ctx,
		q.Name,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		panic(err)
	}
	forever := make(chan struct{})
	go func(ctx context.Context) {
		fmt.Println("Waiting messages")
		for d := range msgs {
			proccessMessage(string(d.Body))
		}
	}(ctx)
	<-forever
}

func proccessMessage(msg string) {
	fmt.Println("message recive", msg)
}
