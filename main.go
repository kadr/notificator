package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"notificator/brokers"
	"notificator/handlers"

	"github.com/gin-gonic/gin"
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
	rabbit := brokers.NewBroker(rabbitConn, &ctx)
	if err != nil {
		fmt.Println(err.Error())
	}
	router := gin.Default()
	handler := handlers.NewHandler(rabbit)
	v1 := router.Group("/api/v1/messages/")
	{
		v1.POST("/message", handler.Message)
	}
	if err := router.Run(":8080"); err != nil {
		panic(err.Error())
	}
	log.Println("Server start on port 8080")
}
