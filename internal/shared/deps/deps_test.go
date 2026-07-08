package deps

import (
	"errors"
	"reflect"
	"testing"
)

type sample struct {
	values []int
}

func TestApplyRunsInOrder(t *testing.T) {
	s := &sample{}
	add := func(n int) Option[sample] {
		return func(t *sample) error {
			t.values = append(t.values, n)
			return nil
		}
	}

	if err := Apply(s, add(1), add(2), add(3)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(s.values, []int{1, 2, 3}) {
		t.Fatalf("options applied out of order: got %v", s.values)
	}
}

func TestApplyStopsAtFirstError(t *testing.T) {
	s := &sample{}
	wantErr := errors.New("boom")
	add := func(n int) Option[sample] {
		return func(t *sample) error {
			t.values = append(t.values, n)
			return nil
		}
	}
	failing := func(t *sample) error { return wantErr }

	err := Apply(s, add(1), failing, add(3))
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected wantErr, got %v", err)
	}
	if !reflect.DeepEqual(s.values, []int{1}) {
		t.Fatalf("expected to stop before third option, got %v", s.values)
	}
}

func TestApplyNoOptions(t *testing.T) {
	s := &sample{}
	if err := Apply(s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s.values) != 0 {
		t.Fatalf("expected empty, got %v", s.values)
	}
}

func TestBuildAllocatesAndReturns(t *testing.T) {
	add := func(n int) Option[sample] {
		return func(t *sample) error {
			t.values = append(t.values, n)
			return nil
		}
	}

	got, err := Build(add(1), add(2))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil result")
	}
	if !reflect.DeepEqual(got.values, []int{1, 2}) {
		t.Fatalf("options not applied: got %v", got.values)
	}
}

func TestBuildReturnsErrorAndNil(t *testing.T) {
	wantErr := errors.New("bad option")
	failing := func(t *sample) error { return wantErr }

	got, err := Build(failing)
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected wantErr, got %v", err)
	}
	if got != nil {
		t.Fatalf("expected nil result on error, got %+v", got)
	}
}

func TestBuildNoOptions(t *testing.T) {
	got, err := Build[sample]()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil zero value")
	}
	if len(got.values) != 0 {
		t.Fatalf("expected zero value, got %v", got.values)
	}
}
