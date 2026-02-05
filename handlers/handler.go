package handlers

import (
	"notificator/brokers"
)

type Handler struct {
	broker brokers.Broker
}

func NewHandler(broker brokers.Broker) Handler {
	return Handler{
		broker: broker,
	}
}
