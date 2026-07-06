package broker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"gophprofile/internal/shared/errors/labelerrors"

	amqp "github.com/rabbitmq/amqp091-go"
)

const AvatarsExchangeName = "avatars"
const labelBroker = "Broker"
const kindDirect = "direct"
const AvatarsThumbnailsQueueName = AvatarsExchangeName + ".thumbnails"
const AvatarsDeletionsQueueName = AvatarsExchangeName + ".deletions"
const Failed = "failed"
const (
	DeadLetterExchangeTableName = "x-dead-letter-exchange"
	DeadLetterRoutingKey        = "x-dead-letter-routing-key"
)

const (
	ContentTypeJson = "application/json"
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

// ExchangeName returns the direct exchange bound to the given queue.
func ExchangeName(queue string) string {
	return queue + ".direct"
}

func (b *Broker) DeclareQueue(name string) error {
	dlx := name + ".dlx"
	dlq := name + ".dlq"
	exchange := ExchangeName(name)
	if err := b.channel.ExchangeDeclare(dlx, kindDirect, true, false, false, false, nil); err != nil {
		return labelerrors.NewLabelError(labelBroker+".DeclareQueue.DLX", err)
	}
	if _, err := b.channel.QueueDeclare(dlq, true, false, false, false, nil); err != nil {
		return labelerrors.NewLabelError(labelBroker+".DeclareQueue.DLQ", err)
	}
	if err := b.channel.QueueBind(dlq, Failed, dlx, false, nil); err != nil {
		return labelerrors.NewLabelError(labelBroker+".DeclareQueue.BindDLQ", err)
	}
	if err := b.channel.ExchangeDeclare(exchange, kindDirect, true, false, false, false, nil); err != nil {
		return labelerrors.NewLabelError(labelBroker+".DeclareQueue.Exchange", err)
	}
	args := amqp.Table{
		DeadLetterExchangeTableName: dlx,
		DeadLetterRoutingKey:        Failed,
	}
	if _, err := b.channel.QueueDeclare(name, true, false, false, false, args); err != nil {
		return labelerrors.NewLabelError(labelBroker+".DeclareQueue.Main", err)
	}
	if err := b.channel.QueueBind(name, name, exchange, false, nil); err != nil {
		return labelerrors.NewLabelError(labelBroker+".DeclareQueue.BindMain", err)
	}
	return nil
}
func (b *Broker) PublishWithContext(ctx context.Context, exchange string, key string, mandatory, immediate bool, msg amqp.Publishing) error {
	if err := b.channel.PublishWithContext(ctx, exchange, key, mandatory, immediate, msg); err != nil {
		return labelerrors.NewLabelError(labelBroker+".Publish", err)
	}
	return nil
}

// PublishJSON marshals the payload and publishes it to the direct exchange bound to the queue.
func (b *Broker) PublishJSON(ctx context.Context, queue string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return labelerrors.NewLabelError(labelBroker+".PublishJSON.Marshal", err)
	}
	return b.PublishRaw(ctx, queue, body)
}

// PublishRaw publishes an already-serialized body to the direct exchange bound to the queue.
func (b *Broker) PublishRaw(ctx context.Context, queue string, body []byte) error {
	return b.PublishWithContext(ctx, ExchangeName(queue), queue, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  ContentTypeJson,
		Body:         body,
	})
}

func (b *Broker) Consume(queue string) (<-chan amqp.Delivery, error) {
	return b.channel.Consume(queue, "", false, false, false, false, nil)
}
