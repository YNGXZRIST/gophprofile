package consumer

import (
	"image"
	"image/color"
	"testing"
)

func TestGetLabel(t *testing.T) {
	tests := []struct {
		size int
		want string
	}{
		{size: 100, want: "100x100"},
		{size: 300, want: "300x300"},
		{size: 1, want: "1x1"},
	}
	for _, tt := range tests {
		if got := getLabel(tt.size); got != tt.want {
			t.Errorf("getLabel(%d) = %q, want %q", tt.size, got, tt.want)
		}
	}
}

func TestThumbKey(t *testing.T) {
	tests := []struct {
		origKey string
		size    int
		want    string
	}{
		{origKey: "orig", size: 100, want: "orig_100x100.jpg"},
		{origKey: "users/abc/avatar", size: 300, want: "users/abc/avatar_300x300.jpg"},
	}
	for _, tt := range tests {
		if got := thumbKey(tt.origKey, tt.size); got != tt.want {
			t.Errorf("thumbKey(%q, %d) = %q, want %q", tt.origKey, tt.size, got, tt.want)
		}
	}
}

func TestResizeImage(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			src.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 128, A: 255})
		}
	}

	for _, size := range []int{100, 300} {
		out := resizeImage(size, src)
		if got := out.Bounds().Dx(); got != size {
			t.Errorf("resizeImage(%d).Dx() = %d, want %d", size, got, size)
		}
		if got := out.Bounds().Dy(); got != size {
			t.Errorf("resizeImage(%d).Dy() = %d, want %d", size, got, size)
		}
	}
}
