package repository

import (
	"context"
	"encoding/json"
	"gophprofile/internal/shared/db/conn"
	"gophprofile/internal/shared/errors/labelerrors"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

const outboxAddQuery = `INSERT INTO outbox (queue, payload, headers) VALUES ($1, $2, $3)`
const outboxFetchUnpublishedQuery = `SELECT id, queue, payload, headers FROM outbox WHERE published_at IS NULL ORDER BY created_at LIMIT $1`
const outboxMarkPublishedQuery = `UPDATE outbox SET published_at = NOW() WHERE id = $1`

// OutboxMessage is a stored event awaiting publication to the broker.
type OutboxMessage struct {
	ID      string
	Queue   string
	Payload []byte
	Headers []byte
}

// OutboxRepository stores and drains the transactional outbox table. Writes
// made through it join the caller's transaction, which is what lets an event
// be committed atomically with the business data it describes; a separate
// relay then fetches and marks the rows.
type OutboxRepository struct {
	base
}

// NewOutboxRepository returns an OutboxRepository that issues its queries on
// db, or on the transaction found in the context when there is one.
func NewOutboxRepository(db *conn.DB) *OutboxRepository {
	return &OutboxRepository{base: base{db: db}}
}

// Add serializes payload and stores it in the outbox for later publication.
func (o *OutboxRepository) Add(ctx context.Context, queue string, payload any) error {
	carrier := propagation.MapCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, carrier)
	headers, err := json.Marshal(carrier)
	if err != nil {
		return labelerrors.NewLabelError(labelRepository+".Outbox.Add.Headers", err)
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return labelerrors.NewLabelError(labelRepository+".Outbox.Add.Marshal", err)
	}
	if _, err = o.q(ctx).ExecContext(ctx, outboxAddQuery, queue, body, headers); err != nil {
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
	if err := s.Scan(&m.ID, &m.Queue, &m.Payload, &m.Headers); err != nil {
		return OutboxMessage{}, err
	}
	return m, nil
}
