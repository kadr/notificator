package services

import (
	"notificator/brokers"
	"notificator/dto"
)

const channel string = "test"

type MessageService struct {
	broker *brokers.Broker
}

type BrokerInterface interface {
	Produce(message string) error
	Consume() (string, error)
}

func NewService(broker *brokers.Broker) MessageService {
	return MessageService{broker: broker}
}

func (m *MessageService) Send(dto dto.MessageDto) error {
	if err := m.broker.Produce(dto.Message, channel); err != nil {
		return err
	}

	return nil
}
