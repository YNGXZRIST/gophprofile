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

type Consumer struct {
	avatar avatarRepo
	broker messageBroker
	s3     storage
	log    *slog.Logger
}
type Props struct {
	Avatar avatarRepo
	Broker messageBroker
	S3     storage
	Log    *slog.Logger
}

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
