package consumer

import (
	"context"
	"errors"
	"testing"
)

func TestDelete_Success(t *testing.T) {
	s3 := &mockStorage{
		deleteFn: func(ctx context.Context, bucket, key string) error {
			return nil
		},
	}
	c := &Consumer{s3: s3, log: testLogger()}

	body := []byte(`{"avatar_id":"a1","s3_keys":["k1","k2","k3"]}`)
	if err := c.delete(context.Background(), body); err != nil {
		t.Fatalf("delete returned error: %v", err)
	}
	if len(s3.deletedKeys) != 3 {
		t.Fatalf("deleted keys = %d, want 3", len(s3.deletedKeys))
	}
	want := map[string]bool{"k1": true, "k2": true, "k3": true}
	for _, k := range s3.deletedKeys {
		if !want[k] {
			t.Errorf("unexpected deleted key %q", k)
		}
	}
}

func TestDelete_OneKeyErrors(t *testing.T) {
	s3 := &mockStorage{
		deleteFn: func(ctx context.Context, bucket, key string) error {
			if key == "k2" {
				return errors.New("delete failed")
			}
			return nil
		},
	}
	c := &Consumer{s3: s3, log: testLogger()}

	body := []byte(`{"avatar_id":"a1","s3_keys":["k1","k2","k3"]}`)
	err := c.delete(context.Background(), body)
	if err == nil {
		t.Fatalf("expected joined error when a key deletion fails")
	}
	if len(s3.deletedKeys) != 3 {
		t.Errorf("expected all 3 keys attempted, got %d", len(s3.deletedKeys))
	}
}

func TestDelete_BadJSON(t *testing.T) {
	c := &Consumer{s3: &mockStorage{}, log: testLogger()}
	if err := c.delete(context.Background(), []byte("{broken")); err == nil {
		t.Fatalf("expected error on bad json")
	}
}
