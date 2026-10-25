package test

import (
	"bytes"
	"errors"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
	"web_dev/modules/media"

	"github.com/gofiber/fiber/v3"
)

// makeTestImage - кодирует изображение нужного формата и размера в байты
func makeTestImage(t *testing.T, format string, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	buf := &bytes.Buffer{}
	switch format {
	case "png":
		if err := png.Encode(buf, img); err != nil {
			t.Fatalf("png.Encode: %v", err)
		}
	case "jpeg":
		if err := jpeg.Encode(buf, img, nil); err != nil {
			t.Fatalf("jpeg.Encode: %v", err)
		}
	case "gif":
		if err := gif.Encode(buf, img, nil); err != nil {
			t.Fatalf("gif.Encode: %v", err)
		}
	}
	return buf.Bytes()
}

func TestMediaDecodeImage(t *testing.T) {
	cases := []struct {
		format string
		w, h   int
	}{
		{"png", 237, 237},
		{"jpeg", 640, 480},
		{"gif", 100, 50},
	}
	for _, tc := range cases {
		raw := makeTestImage(t, tc.format, tc.w, tc.h)

		config, err := media.DecodeImage(raw)
		if err != nil {
			t.Fatalf("DecodeImage(%s) failed: %v", tc.format, err)
		}
		if config.Format != tc.format {
			t.Errorf("DecodeImage(%s).Format = %q", tc.format, config.Format)
		}
		if config.Width != uint16(tc.w) || config.Height != uint16(tc.h) {
			t.Errorf("DecodeImage(%s) = %dx%d, want %dx%d", tc.format, config.Width, config.Height, tc.w, tc.h)
		}
	}
}

func TestMediaDecodeImageRejectsGarbage(t *testing.T) {
	_, err := media.DecodeImage([]byte("definitely not an image, just text"))
	if err == nil {
		t.Fatal("DecodeImage should reject garbage bytes")
	}
	var fe *fiber.Error
	if !errors.As(err, &fe) {
		t.Fatalf("DecodeImage error is not fiber.Error: %v", err)
	}
	if fe.Code != fiber.StatusUnsupportedMediaType {
		t.Errorf("DecodeImage garbage status = %d, want 415", fe.Code)
	}
}
