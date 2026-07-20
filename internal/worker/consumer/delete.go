package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/errors/labelerrors"
	"gophprofile/internal/shared/s3"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

func (c *Consumer) delete(ctxD context.Context, body []byte) error {
	var errs []error
	ctx, span := tracer.Start(ctxD, "delete")
	defer span.End()
	event := broker.AvatarDeleteEvent{}
	if err := json.Unmarshal(body, &event); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to unmarshal event")
		return labelerrors.NewLabelError("Consumer.Delete.Unmarshal", err)
	}
	span.SetAttributes(
		attribute.String("event.id", event.AvatarID),
		attribute.Int("s3.keys.count", len(event.S3Keys)),
	)
	for _, s3Key := range event.S3Keys {
		err := c.executeDelete(ctx, s3.AvatarsBucket, s3Key)
		if err != nil {
			span.RecordError(err)
			errs = append(errs, err)
		}
	}
	if err := errors.Join(errs...); err != nil {
		span.SetStatus(codes.Error, "failed to delete objects")
		return err
	}
	return nil
}
func (c *Consumer) executeDelete(ctx context.Context, bucket, s3Key string) error {
	errD := c.s3.Delete(ctx, bucket, s3Key)
	if errD != nil {
		return labelerrors.NewLabelError("Consumer.Delete.S3", errD)
	}
	return nil
}
