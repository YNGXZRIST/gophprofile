// Package s3 provides a small object storage client over the AWS SDK, targeting
// S3-compatible services such as MinIO. Every operation opens an OpenTelemetry
// client span and wraps failures into labelled errors.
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

// LabelS3 is the prefix used when wrapping storage failures into labelled
// errors, so the failing call site can be identified from the message.
const (
	LabelS3 = "S3"
)

// AvatarsBucket is the bucket holding avatar originals and their thumbnails.
const (
	AvatarsBucket = "avatars"
)

// Config carries the credentials and endpoint settings needed to reach an
// S3-compatible storage service. UseSSL false makes the client talk plain HTTP,
// which is normally only appropriate for a local MinIO instance.
type Config struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	Region    string
	UseSSL    bool
}

// Client is a traced object storage client. It is safe for concurrent use and
// holds no resources that need to be released.
type Client struct {
	client *s3.S3
}

// NewClient builds a Client from cfg using static credentials and path-style
// addressing, which is what S3-compatible servers such as MinIO expect. It only
// prepares the session and does not contact the storage service; use Ping to
// verify reachability and credentials.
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

// Upload stores the contents of reader under objectKey in the given bucket,
// overwriting any existing object with that key. The reader is consumed from
// its current position and may be re-read by the SDK on retries, hence the
// io.ReadSeeker. Failures are recorded on the span and returned as a labelled
// error.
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

// Download reads the whole object into memory and returns its bytes, so it
// should not be used for objects of unbounded size. It returns a labelled error
// when the object cannot be fetched (including when it does not exist) or when
// its body cannot be read to the end.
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

// Delete removes the object with objectKey from the bucket. Following S3
// semantics, deleting a key that does not exist succeeds, so a nil error is not
// proof that an object was present.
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

// Ping checks storage availability for health probes by listing the buckets
// visible to the configured credentials. It returns a labelled error when the
// service is unreachable or the credentials are rejected.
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
