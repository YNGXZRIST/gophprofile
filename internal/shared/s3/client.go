package s3

import (
	"bytes"
	"context"
	"fmt"
	"gophprofile/internal/shared/errors/labelerrors"
	"io"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const (
	LabelS3 = "S3"
)
const (
	AvatarsBucket = "avatars"
)

type Config struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	Region    string
	UseSSL    bool
}
type Client struct {
	client *s3.S3
}

func NewClient(cfg Config) *Client {
	config := &aws.Config{
		Region:           aws.String(cfg.Region),
		Endpoint:         aws.String(cfg.Endpoint),
		S3ForcePathStyle: aws.Bool(true),
		Credentials:      credentials.NewStaticCredentials(cfg.AccessKey, cfg.SecretKey, ""),
		DisableSSL:       aws.Bool(!cfg.UseSSL),
	}

	sess := session.Must(session.NewSession(config))
	client := s3.New(sess)

	return &Client{
		client: client,
	}
}

var tracer = otel.Tracer("gophprofile/internal/shared/s3")

func (s *Client) Upload(ctxU context.Context, bucketName, objectKey string, reader io.ReadSeeker) error {
	ctx, span := tracer.Start(ctxU, "S3.Upload", trace.WithSpanKind(trace.SpanKindClient))
	defer span.End()
	span.SetAttributes(
		attribute.String("aws.s3.bucket", bucketName),
		attribute.String("aws.s3.key", objectKey),
	)
	_, err := s.client.PutObjectWithContext(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey),
		Body:   reader,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Failed to upload object")
		return labelerrors.NewLabelError(LabelS3+"Upload.PutObjectWithContext", fmt.Errorf("failed to upload object: %w", err))
	}
	return nil
}
func (s *Client) Download(ctxU context.Context, bucketName, objectKey string) ([]byte, error) {
	ctx, span := tracer.Start(ctxU, "S3.Download", trace.WithSpanKind(trace.SpanKindClient))
	defer span.End()
	span.SetAttributes(
		attribute.String("aws.s3.bucket", bucketName),
		attribute.String("aws.s3.key", objectKey),
	)
	result, err := s.client.GetObjectWithContext(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return nil, labelerrors.NewLabelError(LabelS3+"Download.GetObjectWithContext", fmt.Errorf("failed to download object: %w", err))
	}
	defer result.Body.Close()
	buf := &bytes.Buffer{}
	_, err = io.Copy(buf, result.Body)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Failed to download object")
		return nil, labelerrors.NewLabelError(LabelS3+"Download.Copy", fmt.Errorf("failed to read object data: %w", err))
	}

	return buf.Bytes(), nil
}
func (s *Client) Delete(ctxU context.Context, bucketName, objectKey string) error {
	ctx, span := tracer.Start(ctxU, "S3.Delete", trace.WithSpanKind(trace.SpanKindClient))
	defer span.End()
	span.SetAttributes(
		attribute.String("aws.s3.bucket", bucketName),
		attribute.String("aws.s3.key", objectKey),
	)
	_, err := s.client.DeleteObjectWithContext(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to delete object")
		return labelerrors.NewLabelError(LabelS3+"Delete.DeleteObjectWithContext", fmt.Errorf("failed to delete object: %w", err))
	}
	return nil
}
func (s *Client) Ping(ctx context.Context) error {
	_, err := s.client.ListBucketsWithContext(ctx, &s3.ListBucketsInput{})
	if err != nil {
		return labelerrors.NewLabelError(
			LabelS3+"Ping.ListBucketsWithContext",
			fmt.Errorf("storage is unreachable or bad credentials: %w", err),
		)
	}
	return nil
}
