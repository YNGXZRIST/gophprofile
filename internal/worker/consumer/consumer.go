// Package consumer processes avatar events delivered over RabbitMQ: it
// generates the 100x100 and 300x300 thumbnails and removes avatar objects from
// S3. Handlers are idempotent, so a redelivered message is safe to process
// again; a message whose handler fails is rejected without requeue and ends up
// in the dead letter queue. Trace context is propagated through the message
// headers.
package consumer

import (
	"context"
	"errors"
	"fmt"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/logger"
	"log/slog"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// Consumer subscribes to the avatar queues and applies the matching handler to
// every delivery, acknowledging it on success and rejecting it into the dead
// letter queue on failure. Build one with NewConsumer and drive it with Run.
type Consumer struct {
	avatar avatarRepo
	broker messageBroker
	s3     storage
	log    *slog.Logger
}

// Props carries the collaborators a Consumer needs: the avatar repository, the
// message broker, the object storage client and the logger.
type Props struct {
	Avatar avatarRepo
	Broker messageBroker
	S3     storage
	Log    *slog.Logger
}

// NewConsumer returns a Consumer wired with the collaborators from props. It
// opens no connections by itself; subscriptions are created by Run.
func NewConsumer(props Props) *Consumer {
	return &Consumer{
		avatar: props.Avatar,
		broker: props.Broker,
		s3:     props.S3,
		log:    props.Log,
	}
}

const messageId = "messaging.destination.name"
const messageQueue = "messaging.destination.name"

var tracer = otel.Tracer("gophprofile/internal/worker/consumer")

// Run consumes the thumbnail and deletion queues in parallel and blocks until
// both subscriptions stop. A subscription stops when ctx is cancelled or when
// the broker closes its delivery channel; a queue that cannot be consumed at
// all is logged and given up on. Handler errors are logged, not returned, so
// the worker keeps processing the remaining messages.
func (c *Consumer) Run(ctx context.Context) {
	wg := sync.WaitGroup{}
	wg.Add(2)

	go func() {
		defer wg.Done()
		c.subscribe(ctx, broker.AvatarsThumbnailsQueueName, c.resize)
	}()
	go func() {
		defer wg.Done()
		c.subscribe(ctx, broker.AvatarsDeletionsQueueName, c.delete)
	}()

	wg.Wait()
}
func (c *Consumer) subscribe(ctx context.Context, queue string, fn func(context.Context, []byte) error) {
	msgs, err := c.broker.Consume(queue)
	if err != nil {
		c.log.ErrorContext(ctx, "get consume errors", slog.Any(logger.Error, err))
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-msgs:
			if !ok {
				return
			}
			err = c.handleEvent(ctx, queue, msg, fn)
			if err != nil {
				c.log.ErrorContext(ctx, "handleEvent", slog.Any(logger.Error, err), slog.Any("msg", msg))
			}
		}
	}
}
func (c *Consumer) handleEvent(ctxE context.Context, queue string, msg amqp.Delivery, fn func(context.Context, []byte) error) error {
	var errs []error
	carrier := propagation.MapCarrier{}
	for k, v := range msg.Headers {
		if s, okS := v.(string); okS {
			carrier[k] = s
		}
	}
	ctx := otel.GetTextMapPropagator().Extract(ctxE, carrier)
	ctx, span := tracer.Start(ctx, "process "+queue, trace.WithSpanKind(trace.SpanKindConsumer))
	defer span.End()
	span.SetAttributes(
		attribute.String(messageQueue, queue),
		attribute.String(messageId, msg.MessageId),
	)
	c.log.InfoContext(ctx, "processing message",
		slog.String(messageQueue, queue),
		slog.String(messageId, msg.MessageId))
	if err := fn(ctx, msg.Body); err != nil {

		errs = append(errs, err)
		span.RecordError(err)
		span.SetStatus(codes.Error, "handle failed")

		if err = msg.Nack(false, false); err != nil {
			span.AddEvent("nack failed")
			errs = append(errs, fmt.Errorf("nack %s: %w", queue, err))
		}

		return errors.Join(errs...)

	}
	if err := msg.Ack(false); err != nil {

		span.RecordError(err)
		span.SetStatus(codes.Error, "ack failed")
		return fmt.Errorf("ack %s: %w", queue, err)

	}
	return nil
}
