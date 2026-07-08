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

func (s *Client) Upload(ctx context.Context, bucketName, objectKey string, reader io.ReadSeeker) error {
	_, err := s.client.PutObjectWithContext(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey),
		Body:   reader,
	})
	if err != nil {
		return labelerrors.NewLabelError(LabelS3+"Upload.PutObjectWithContext", fmt.Errorf("failed to upload object: %v", err))
	}
	return nil
}
func (s *Client) Download(ctx context.Context, bucketName, objectKey string) ([]byte, error) {
	result, err := s.client.GetObjectWithContext(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return nil, labelerrors.NewLabelError(LabelS3+"Download.GetObjectWithContext", fmt.Errorf("failed to download object: %v", err))
	}
	defer result.Body.Close()
	buf := &bytes.Buffer{}
	_, err = io.Copy(buf, result.Body)
	if err != nil {
		return nil, labelerrors.NewLabelError(LabelS3+"Download.Copy", fmt.Errorf("failed to read object data: %v", err))
	}

	return buf.Bytes(), nil
}
func (s *Client) Delete(ctx context.Context, bucketName, objectKey string) error {
	_, err := s.client.DeleteObjectWithContext(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return labelerrors.NewLabelError(LabelS3+"Delete.DeleteObjectWithContext", fmt.Errorf("failed to delete object: %v", err))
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
