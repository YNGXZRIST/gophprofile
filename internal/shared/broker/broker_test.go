package broker

import "testing"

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
