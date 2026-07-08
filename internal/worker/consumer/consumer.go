package consumer

import (
	"context"
	"gophprofile/internal/shared/broker"
	"log/slog"
	"sync"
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
		c.log.Error("consume", "err", err)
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
			if err = fn(ctx, msg.Body); err != nil {
				c.log.Error("handle message", "err", err)
				err = msg.Nack(false, false)
				if err != nil {
					c.log.Error("nack", "err", err)
				}
				continue
			}
			err = msg.Ack(false)
			if err != nil {
				c.log.Error("ack", "err", err)
			}
		}
	}
}
