// Package broker provides a thin RabbitMQ (AMQP 0-9-1) wrapper used to publish
// and consume avatar processing events. It owns the topology conventions of the
// project: every queue gets its own direct exchange plus a dead-letter exchange
// and queue, so messages rejected by a consumer are parked instead of lost.
package broker

import (
	"context"
	"errors"
	"fmt"
	"gophprofile/internal/shared/errors/labelerrors"

	amqp "github.com/rabbitmq/amqp091-go"
)

// AvatarsExchangeName is the common prefix shared by every avatar-related queue.
const AvatarsExchangeName = "avatars"
const labelBroker = "Broker"
const kindDirect = "direct"

// AvatarsThumbnailsQueueName is the queue carrying thumbnail generation requests.
const AvatarsThumbnailsQueueName = AvatarsExchangeName + ".thumbnails"

// AvatarsDeletionsQueueName is the queue carrying avatar deletion requests.
const AvatarsDeletionsQueueName = AvatarsExchangeName + ".deletions"

// Failed is the routing key under which dead-lettered messages are re-published
// to the dead-letter exchange and bound to the dead-letter queue.
const Failed = "failed"

// Dead-letter arguments passed in the amqp.Table when declaring a main queue.
// They tell the broker where to route messages that are rejected or expire.
const (
	DeadLetterExchangeTableName = "x-dead-letter-exchange"
	DeadLetterRoutingKey        = "x-dead-letter-routing-key"
)

// Content types used for message payloads published by this package.
const (
	ContentTypeJson = "application/json"
)

// Broker holds an AMQP connection together with a single channel opened on it.
// It is created by NewBroker and must be released with Close. A Broker is not
// safe for concurrent publishing because it shares one underlying channel.
type Broker struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

// NewBroker dials the AMQP server at url and opens a channel on the connection.
// It returns an error if the connection cannot be established or the channel
// cannot be opened; in the latter case the connection is closed and any close
// error is joined into the returned error. The caller owns the returned Broker
// and must call Close on it.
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

// Close shuts down the channel and then the connection, always attempting both
// even if the first one fails. Any errors are joined and returned together.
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

// Ping reports the liveness of the broker for health checks. It performs no
// network round trip: it only verifies that the local connection has not been
// closed, and returns an error when it has.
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

// DeclareQueue sets up the full durable topology for the named queue: a
// dead-letter exchange and queue bound by the Failed routing key, a direct
// exchange for the queue itself, and the queue configured to dead-letter into
// them. It is idempotent and safe to call on every start-up. Errors from any
// step are wrapped with a label identifying the failing declaration.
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

// PublishWithContext publishes msg on the channel, aborting if ctx is done
// before the frame is written. Publishing is asynchronous: a nil error means
// the message was handed to the broker, not that it was routed or persisted.
// Failures are wrapped with a broker label.
func (b *Broker) PublishWithContext(ctx context.Context, exchange string, key string, mandatory, immediate bool, msg amqp.Publishing) error {
	if err := b.channel.PublishWithContext(ctx, exchange, key, mandatory, immediate, msg); err != nil {
		return labelerrors.NewLabelError(labelBroker+".Publish", err)
	}
	return nil
}

// PublishRaw publishes an already-serialized body to the direct exchange bound to the queue.
func (b *Broker) PublishRaw(ctx context.Context, queue, id string, body []byte, headers amqp.Table) error {
	return b.PublishWithContext(ctx, ExchangeName(queue), queue, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  ContentTypeJson,
		MessageId:    id,
		Body:         body,
		Headers:      headers,
	})
}

// Consume starts delivering messages from the queue on the shared channel and
// returns the delivery stream. Auto-acknowledgement is disabled, so each
// delivery must be acknowledged or rejected by the caller; rejected messages
// are dead-lettered according to the topology created by DeclareQueue. The
// channel is closed when the underlying AMQP channel or connection goes away.
func (b *Broker) Consume(queue string) (<-chan amqp.Delivery, error) {
	return b.channel.Consume(queue, "", false, false, false, false, nil)
}
