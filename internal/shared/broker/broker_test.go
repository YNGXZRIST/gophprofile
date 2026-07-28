package broker

import "testing"

func TestNewBroker_DialError(t *testing.T) {
	if _, err := NewBroker("amqp://guest:guest@127.0.0.1:1/"); err == nil {
		t.Fatal("expected dial error for unreachable broker")
	}
}

func TestExchangeName(t *testing.T) {
	tests := []struct {
		name  string
		queue string
		want  string
	}{
		{name: "simple queue", queue: "avatars", want: "avatars.direct"},
		{name: "thumbnails queue", queue: AvatarsThumbnailsQueueName, want: "avatars.thumbnails.direct"},
		{name: "empty queue", queue: "", want: ".direct"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExchangeName(tt.queue); got != tt.want {
				t.Fatalf("ExchangeName(%q) = %q, want %q", tt.queue, got, tt.want)
			}
		})
	}
}
