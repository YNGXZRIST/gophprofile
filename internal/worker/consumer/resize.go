package consumer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"gophprofile/internal/domain"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/errors/labelerrors"
	"gophprofile/internal/shared/s3"
	"image"
	"image/jpeg"
	_ "image/png"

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

func (c *Consumer) resize(ctx context.Context, body []byte) error {
	event := broker.AvatarUploadEvent{}
	if err := json.Unmarshal(body, &event); err != nil {
		return labelerrors.NewLabelError("Consumer.Resize.Unmarshal", err)
	}

	if err := c.avatar.SetStatus(ctx, event.AvatarID, domain.StatusRunning); err != nil {
		return labelerrors.NewLabelError("Consumer.Resize.SetRunning", err)
	}

	res, err := c.process(ctx, event)
	if err != nil {
		if errS := c.avatar.SetStatus(ctx, event.AvatarID, domain.StatusFailed); errS != nil {
			c.log.Error("set failed status", "avatar_id", event.AvatarID, "err", errS)
		}
		return err
	}

	if err := c.avatar.SetProcessed(ctx, event.AvatarID, res.width, res.height, res.keys); err != nil {
		return labelerrors.NewLabelError("Consumer.Resize.SetProcessed", err)
	}
	return nil
}

func (c *Consumer) process(ctx context.Context, event broker.AvatarUploadEvent) (resizeResult, error) {
	b, err := c.s3.Download(ctx, s3.AvatarsBucket, event.S3Key)
	if err != nil {
		return resizeResult{}, labelerrors.NewLabelError("Consumer.Resize.Download", err)
	}

	src, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return resizeResult{}, labelerrors.NewLabelError("Consumer.Resize.Decode", err)
	}

	thumbs, err := c.getThumbnails(ctx, event.S3Key, src)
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

func (c *Consumer) getThumbnails(ctx context.Context, origKey string, img image.Image) ([]thumbnails, error) {
	gr, gctx := errgroup.WithContext(ctx)
	thumbs := make([]thumbnails, len(thumbnailSizes))
	for i, size := range thumbnailSizes {
		gr.Go(func() error {
			resized := resizeImage(size, img)
			var buf bytes.Buffer
			if err := jpeg.Encode(&buf, resized, &jpeg.Options{Quality: 85}); err != nil {
				return labelerrors.NewLabelError("Consumer.Resize.Encode", err)
			}
			key := thumbKey(origKey, size)
			if err := c.s3.Upload(gctx, s3.AvatarsBucket, key, bytes.NewReader(buf.Bytes())); err != nil {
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
