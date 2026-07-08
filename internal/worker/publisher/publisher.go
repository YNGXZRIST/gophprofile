package publisher

import (
	"context"
	"gophprofile/internal/repository"
	"log"
	"time"
)

const limit = 100

type outboxRepo interface {
	FetchUnpublished(ctx context.Context, limit int) ([]repository.OutboxMessage, error)
	MarkPublished(ctx context.Context, id string) error
}

type messageBroker interface {
	PublishRaw(ctx context.Context, queue string, body []byte) error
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
		if err = p.broker.PublishRaw(ctx, event.Queue, event.Payload); err != nil {
			log.Println(err)
			return
		}
		if err = p.outbox.MarkPublished(ctx, event.ID); err != nil {
			log.Println(err)
			return
		}
	}
}
