package repository

import (
	"context"
	"encoding/json"
	"gophprofile/internal/shared/db/conn"
	"gophprofile/internal/shared/errors/labelerrors"
)

const outboxAddQuery = `INSERT INTO outbox (queue, payload) VALUES ($1, $2)`
const outboxFetchUnpublishedQuery = `SELECT id, queue, payload FROM outbox WHERE published_at IS NULL ORDER BY created_at LIMIT $1`
const outboxMarkPublishedQuery = `UPDATE outbox SET published_at = NOW() WHERE id = $1`

// OutboxMessage is a stored event awaiting publication to the broker.
type OutboxMessage struct {
	ID      string
	Queue   string
	Payload []byte
}

type OutboxRepository struct {
	base
}

func NewOutboxRepository(db *conn.DB) *OutboxRepository {
	return &OutboxRepository{base: base{db: db}}
}

// Add serializes payload and stores it in the outbox for later publication.
func (o *OutboxRepository) Add(ctx context.Context, queue string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return labelerrors.NewLabelError(labelRepository+".Outbox.Add.Marshal", err)
	}
	if _, err = o.q(ctx).ExecContext(ctx, outboxAddQuery, queue, body); err != nil {
		return labelerrors.NewLabelError(labelRepository+".Outbox.Add", err)
	}
	return nil
}

// FetchUnpublished returns up to limit messages that have not been published yet.
func (o *OutboxRepository) FetchUnpublished(ctx context.Context, limit int) ([]OutboxMessage, error) {
	return queryRows(ctx, o.q(ctx), labelRepository+".Outbox.FetchUnpublished", outboxFetchUnpublishedQuery, scanOutbox, limit)
}

// MarkPublished marks the message as published.
func (o *OutboxRepository) MarkPublished(ctx context.Context, id string) error {
	if _, err := o.q(ctx).ExecContext(ctx, outboxMarkPublishedQuery, id); err != nil {
		return labelerrors.NewLabelError(labelRepository+".Outbox.MarkPublished", err)
	}
	return nil
}

func scanOutbox(s scanner) (OutboxMessage, error) {
	var m OutboxMessage
	if err := s.Scan(&m.ID, &m.Queue, &m.Payload); err != nil {
		return OutboxMessage{}, err
	}
	return m, nil
}
