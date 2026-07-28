package publisher

import (
	"context"
	"encoding/json"
	"fmt"
	"gophprofile/internal/repository"
	"gophprofile/internal/shared/errors/labelerrors"
	"gophprofile/internal/worker/metrics"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

const limit = 100
const labelPublisher = "Publisher"
const (
	StatusSuccess = "success"
	StatusFailed  = "failed"
)

type outboxRepo interface {
	FetchUnpublished(ctx context.Context, limit int) ([]repository.OutboxMessage, error)
	MarkPublished(ctx context.Context, id string) error
}

type messageBroker interface {
	PublishRaw(ctx context.Context, queue, id string, body []byte, headers amqp.Table) error
}

type Publisher struct {
	interval time.Duration
	outbox   outboxRepo
	broker   messageBroker
}
type Props struct {
	Interval time.Duration
	Outbox   outboxRepo
	Broker   messageBroker
}

var tracer = otel.Tracer("gophprofile/internal/server/worker/publisher")

func NewPublisher(props Props) *Publisher {
	return &Publisher{
		interval: props.Interval,
		outbox:   props.Outbox,
		broker:   props.Broker,
	}
}
func (p *Publisher) Run(ctx context.Context) {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.processBatch(ctx)
		}
	}
}
func (p *Publisher) processBatch(ctx context.Context) {
	events, err := p.outbox.FetchUnpublished(ctx, limit)
	if err != nil {
		log.Println(err)
		return
	}
	for _, event := range events {
		err := p.publishEvent(ctx, event)
		if err != nil {
			log.Println(err)
		}
	}
}
func (p *Publisher) publishEvent(ctx context.Context, event repository.OutboxMessage) (err error) {
	carrier, headers, err := getEventHeaders(event.Headers)
	if err != nil {
		return fmt.Errorf("get event headers: %w", err)
	}
	msgCtx := otel.GetTextMapPropagator().Extract(ctx, carrier)
	msgCtx, span := tracer.Start(msgCtx, "publish "+event.Queue, trace.WithSpanKind(trace.SpanKindProducer))
	defer span.End()
	defer func() {
		status := StatusSuccess
		if err != nil {
			status = StatusFailed
		}
		metrics.TasksProcessed.Add(msgCtx, 1, metric.WithAttributes(
			attribute.String("queue", event.Queue),
			attribute.String("status", status),
		))
	}()
	span.SetAttributes(attribute.String("publish.queue", event.Queue), attribute.String("publish.id", event.ID))
	if err = p.broker.PublishRaw(msgCtx, event.Queue, event.ID, event.Payload, headers); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "publish failed")
		return fmt.Errorf("publish event: %w", err)
	}
	if err = p.outbox.MarkPublished(msgCtx, event.ID); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "mark published failed")
		return fmt.Errorf("mark published event: %w", err)
	}
	return nil
}
func getEventHeaders(bytes []byte) (propagation.MapCarrier, amqp.Table, error) {
	var carrier propagation.MapCarrier
	if len(bytes) > 0 {
		err := json.Unmarshal(bytes, &carrier)
		if err != nil {
			return carrier, amqp.Table{}, labelerrors.NewLabelError(labelPublisher+".getEventHeaders", err)
		}
	}
	table := amqp.Table{}
	for k, v := range carrier {
		table[k] = v
	}
	return carrier, table, nil
}
