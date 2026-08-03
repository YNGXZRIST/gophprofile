package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/errors/labelerrors"
	"gophprofile/internal/shared/s3"
	"log/slog"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

// Attribute keys used for the trace spans and log records emitted while
// handling avatar events: the avatar identifier, the number of S3 keys the
// event refers to and the raw event payload recorded when it cannot be parsed.
const (
	AttrAvatarID   = "avatar.id"
	AttrS3KeyCount = "s3.keys.count"
	AttrEventBody  = "event.body"
)

func (c *Consumer) delete(ctxD context.Context, body []byte) error {
	ctx, span := tracer.Start(ctxD, "delete")
	defer span.End()

	event := broker.AvatarDeleteEvent{}
	if err := json.Unmarshal(body, &event); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to unmarshal event")
		span.SetAttributes(attribute.String(AttrEventBody, string(body)))
		return labelerrors.NewLabelError("Consumer.Delete.Unmarshal", err)
	}

	span.SetAttributes(
		attribute.String(AttrAvatarID, event.AvatarID),
		attribute.Int(AttrS3KeyCount, len(event.S3Keys)),
	)
	c.log.InfoContext(ctx, "deleting avatar objects",
		slog.String(AttrAvatarID, event.AvatarID),
		slog.Int(AttrS3KeyCount, len(event.S3Keys)),
	)

	var errs []error
	for _, s3Key := range event.S3Keys {
		if err := c.executeDelete(ctx, s3.AvatarsBucket, s3Key); err != nil {
			span.RecordError(err)
			errs = append(errs, err)
		}
	}
	if err := errors.Join(errs...); err != nil {
		span.SetStatus(codes.Error, "failed to delete objects")
		return err
	}

	c.log.InfoContext(ctx, "avatar objects deleted",
		slog.String(AttrAvatarID, event.AvatarID),
		slog.Int(AttrS3KeyCount, len(event.S3Keys)),
	)
	return nil
}
func (c *Consumer) executeDelete(ctx context.Context, bucket, s3Key string) error {
	errD := c.s3.Delete(ctx, bucket, s3Key)
	if errD != nil {
		return labelerrors.NewLabelError("Consumer.Delete.S3", errD)
	}
	return nil
}
