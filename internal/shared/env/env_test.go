package env

import (
	"os"
	"testing"
)

func TestGet(t *testing.T) {
	tests := []struct {
		name     string
		set      bool
		value    string
		fallback string
		want     string
	}{
		{name: "value present", set: true, value: "custom", fallback: "fb", want: "custom"},
		{name: "empty falls back", set: true, value: "", fallback: "fb", want: "fb"},
		{name: "unset falls back", set: false, fallback: "fb", want: "fb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const key = "GOPHPROFILE_TEST_GET"
			if tt.set {
				t.Setenv(key, tt.value)
			} else {
				t.Setenv(key, "sentinel")
				if err := os.Unsetenv(key); err != nil {
					t.Fatalf("unset: %v", err)
				}
			}
			if got := Get(key, tt.fallback); got != tt.want {
				t.Fatalf("Get() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetBool(t *testing.T) {
	tests := []struct {
		name     string
		set      bool
		value    string
		fallback bool
		want     bool
	}{
		{name: "true", set: true, value: "true", fallback: false, want: true},
		{name: "false", set: true, value: "false", fallback: true, want: false},
		{name: "numeric one", set: true, value: "1", fallback: false, want: true},
		{name: "invalid falls back true", set: true, value: "notabool", fallback: true, want: true},
		{name: "invalid falls back false", set: true, value: "notabool", fallback: false, want: false},
		{name: "unset falls back", set: false, fallback: true, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const key = "GOPHPROFILE_TEST_GETBOOL"
			if tt.set {
				t.Setenv(key, tt.value)
			} else {
				t.Setenv(key, "sentinel")
				if err := os.Unsetenv(key); err != nil {
					t.Fatalf("unset: %v", err)
				}
			}
			if got := GetBool(key, tt.fallback); got != tt.want {
				t.Fatalf("GetBool() = %v, want %v", got, tt.want)
			}
		})
	}
}
