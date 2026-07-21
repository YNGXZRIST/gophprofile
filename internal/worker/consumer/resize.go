package consumer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"gophprofile/internal/domain"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/errors/labelerrors"
	"gophprofile/internal/shared/logger"
	"gophprofile/internal/shared/s3"
	"image"
	"image/jpeg"
	_ "image/png"
	"log/slog"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
	"golang.org/x/sync/errgroup"
)

var thumbnailSizes = [2]int{100, 300}

type thumbnails struct {
	label string
	key   string
}

type resizeResult struct {
	width  int
	height int
	keys   domain.ThumbnailKeys
}

func (c *Consumer) resize(ctxR context.Context, body []byte) error {
	ctx, span := tracer.Start(ctxR, "resize")
	defer span.End()
	event := broker.AvatarUploadEvent{}
	if err := json.Unmarshal(body, &event); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "error unmarshalling body")
		return labelerrors.NewLabelError("Consumer.Resize.Unmarshal", err)
	}
	span.SetAttributes(attribute.String("event.type", "resize"), attribute.String("event.id", event.AvatarID))
	if err := c.avatar.SetStatus(ctx, event.AvatarID, domain.StatusRunning); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "error setting avatar status")
		return labelerrors.NewLabelError("Consumer.Resize.SetRunning", err)
	}

	res, err := c.process(ctx, event)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "error processing event")
		if errS := c.avatar.SetStatus(ctx, event.AvatarID, domain.StatusFailed); errS != nil {
			span.RecordError(errS)
			span.AddEvent("error setting avatar status")
			c.log.ErrorContext(ctx, "set failed status", slog.String("avatar.id", event.AvatarID), slog.Any(logger.Error, err))
		}
		return err
	}

	if errU := c.avatar.SetProcessed(ctx, event.AvatarID, res.width, res.height, res.keys); errU != nil {
		span.RecordError(errU)
		span.SetStatus(codes.Error, "error setting avatar processed")
		return labelerrors.NewLabelError("Consumer.Resize.SetProcessed", errU)
	}
	return nil
}

func (c *Consumer) process(ctxP context.Context, event broker.AvatarUploadEvent) (resizeResult, error) {
	b, err := c.s3.Download(ctxP, s3.AvatarsBucket, event.S3Key)
	if err != nil {
		return resizeResult{}, labelerrors.NewLabelError("Consumer.Resize.Download", err)
	}
	_, span := tracer.Start(ctxP, "image.Decode")
	defer span.End()
	src, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "error decoding image")
		span.End()
		return resizeResult{}, labelerrors.NewLabelError("Consumer.Resize.Decode", err)
	}
	span.End()

	thumbs, err := c.getThumbnails(ctxP, event.S3Key, src)
	if err != nil {
		return resizeResult{}, err
	}

	keys := make(domain.ThumbnailKeys, len(thumbs))
	for _, t := range thumbs {
		keys[t.label] = t.key
	}

	bounds := src.Bounds()
	return resizeResult{width: bounds.Dx(), height: bounds.Dy(), keys: keys}, nil
}

func (c *Consumer) getThumbnails(ctxT context.Context, origKey string, img image.Image) ([]thumbnails, error) {
	ctx, span := tracer.Start(ctxT, "getThumbnails")
	defer span.End()
	span.SetAttributes(attribute.Int("thumbnails.count", len(thumbnailSizes)))

	gr, gctx := errgroup.WithContext(ctx)
	thumbs := make([]thumbnails, len(thumbnailSizes))
	for i, size := range thumbnailSizes {
		gr.Go(func() error {
			tCtx, tSpan := tracer.Start(gctx, "thumbnail")
			defer tSpan.End()
			tSpan.SetAttributes(attribute.Int("thumbnail.size", size))

			resized := resizeImage(size, img)
			var buf bytes.Buffer
			if err := jpeg.Encode(&buf, resized, &jpeg.Options{Quality: 85}); err != nil {
				tSpan.RecordError(err)
				tSpan.SetStatus(codes.Error, "encode failed")
				return labelerrors.NewLabelError("Consumer.Resize.Encode", err)
			}
			key := thumbKey(origKey, size)
			if err := c.s3.Upload(tCtx, s3.AvatarsBucket, key, bytes.NewReader(buf.Bytes())); err != nil {
				tSpan.RecordError(err)
				tSpan.SetStatus(codes.Error, "upload failed")
				return labelerrors.NewLabelError("Consumer.Resize.Upload", err)
			}
			thumbs[i] = thumbnails{label: getLabel(size), key: key}
			return nil
		})
	}
	if err := gr.Wait(); err != nil {
		return nil, err
	}
	return thumbs, nil
}

func resizeImage(size int, img image.Image) image.Image {
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.BiLinear.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Over, nil)
	return dst
}

func thumbKey(origKey string, size int) string {
	return fmt.Sprintf("%s_%dx%d.jpg", origKey, size, size)
}

func getLabel(size int) string {
	return fmt.Sprintf("%[1]dx%[1]d", size)
}
