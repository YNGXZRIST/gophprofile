package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/errors/labelerrors"
	"gophprofile/internal/shared/s3"
)

func (c *Consumer) delete(ctx context.Context, body []byte) error {
	var errs []error
	event := broker.AvatarDeleteEvent{}
	if err := json.Unmarshal(body, &event); err != nil {
		return labelerrors.NewLabelError("Consumer.Delete.Unmarshal", err)
	}
	for _, s3Key := range event.S3Keys {
		err := c.executeDelete(ctx, s3.AvatarsBucket, s3Key)
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
func (c *Consumer) executeDelete(ctx context.Context, bucket, s3Key string) error {
	errD := c.s3.Delete(ctx, bucket, s3Key)
	if errD != nil {
		return labelerrors.NewLabelError("Consumer.Delete.S3", errD)
	}
	return nil
}
