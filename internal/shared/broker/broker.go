package broker

import (
	"errors"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Broker struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewBroker(url string) (*Broker, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}
	channel, err := conn.Channel()
	if err != nil {
		var errs []error
		errClose := conn.Close()
		if errClose != nil {
			errs = append(errs, fmt.Errorf("failed to close connection: %w", errClose))
		}
		errs = append(errs, fmt.Errorf("failed to open channel: %w", err))
		return nil, errors.Join(errs...)
	}
	return &Broker{conn: conn, channel: channel}, nil
}
func (b *Broker) Close() error {
	var errs []error
	if err := b.channel.Close(); err != nil {
		errs = append(errs, err)
	}
	if err := b.conn.Close(); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
func (b *Broker) Ping() error {
	isClosed := b.conn.IsClosed()
	if isClosed {
		return errors.New("connection is already closed")
	}
	return nil
}
