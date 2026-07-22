package s3

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return NewClient(Config{
		Endpoint:  srv.URL,
		AccessKey: "test",
		SecretKey: "test",
		Bucket:    AvatarsBucket,
		Region:    "us-east-1",
		UseSSL:    false,
	})
}

func okHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "application/xml")
			_, _ = io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?><ListAllMyBucketsResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><Owner><ID>1</ID><DisplayName>test</DisplayName></Owner><Buckets></Buckets></ListAllMyBucketsResult>`)
			return
		}
		_, _ = io.WriteString(w, "payload-bytes")
	case http.MethodPut:
		w.WriteHeader(http.StatusOK)
	case http.MethodDelete:
		w.WriteHeader(http.StatusNoContent)
	}
}

func failHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusForbidden)
	_, _ = io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?><Error><Code>AccessDenied</Code><Message>denied</Message></Error>`)
}

func TestUpload_Success(t *testing.T) {
	c := testClient(t, okHandler)
	if err := c.Upload(context.Background(), AvatarsBucket, "key.png", strings.NewReader("data")); err != nil {
		t.Fatalf("Upload: %v", err)
	}
}

func TestUpload_Error(t *testing.T) {
	c := testClient(t, failHandler)
	if err := c.Upload(context.Background(), AvatarsBucket, "key.png", strings.NewReader("data")); err == nil {
		t.Fatal("expected error")
	}
}

func TestDownload_Success(t *testing.T) {
	c := testClient(t, okHandler)
	data, err := c.Download(context.Background(), AvatarsBucket, "key.png")
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	if string(data) != "payload-bytes" {
		t.Fatalf("data = %q, want %q", string(data), "payload-bytes")
	}
}

func TestDownload_Error(t *testing.T) {
	c := testClient(t, failHandler)
	if _, err := c.Download(context.Background(), AvatarsBucket, "key.png"); err == nil {
		t.Fatal("expected error")
	}
}

func TestDelete_Success(t *testing.T) {
	c := testClient(t, okHandler)
	if err := c.Delete(context.Background(), AvatarsBucket, "key.png"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}

func TestDelete_Error(t *testing.T) {
	c := testClient(t, failHandler)
	if err := c.Delete(context.Background(), AvatarsBucket, "key.png"); err == nil {
		t.Fatal("expected error")
	}
}

func TestPing_Success(t *testing.T) {
	c := testClient(t, okHandler)
	if err := c.Ping(context.Background()); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

func TestPing_Error(t *testing.T) {
	c := testClient(t, failHandler)
	if err := c.Ping(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}
