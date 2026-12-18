package media

import (
	"bytes"
	_ "embed"
	"image"
	_ "image/gif"  // регистрация формата для DecodeConfig
	_ "image/jpeg" // регистрация формата для DecodeConfig
	_ "image/png"  // регистрация формата для DecodeConfig
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
)

// ProductImageRaw - фото товаров на первичном сидировании:
// вшито в бинарник (go:embed), чтобы не зависеть от содержимого Docker-образа
//
//go:embed assets/pila.png
var ProductImageRaw []byte

// Subdirectories inside the media directory
const (
	DirAvatars  = "avatars"
	DirProducts = "products"
)

// MediaDir - directory with files uploaded to the server.
// Can be overridden via MEDIA_DIR (e.g. /app/media in the container).
func MediaDir() string {
	if dir := os.Getenv("MEDIA_DIR"); dir != "" {
		return dir
	}
	return "media"
}

// Subdir - path to a subdirectory of media (MEDIA_DIR/<name>), with directory creation
func Subdir(name string) string {
	dir := filepath.Join(MediaDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Printf("MEDIA: failed to create directory %q: %v", dir, err)
	}
	return dir
}

// ImageConfig - detected image parameters
type ImageConfig struct {
	Format string // "png", "jpeg", "gif"
	Width  uint16
	Height uint16
}

// DecodeImage - determines the format and dimensions of the image (without decoding the canvas).
// Only images that the standard library "sees" are allowed: png, jpeg, gif
func DecodeImage(raw []byte) (ImageConfig, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return ImageConfig{}, fiber.NewError(fiber.StatusUnsupportedMediaType, "file is not an image (png, jpeg, gif)")
	}
	return ImageConfig{
		Format: format,
		Width:  uint16(cfg.Width),
		Height: uint16(cfg.Height),
	}, nil
}

// Routes - mounts serving of files from the media directory:
//
//	GET /media/avatars/... - users' avatars
//	GET /media/products/... - product photos
func Routes(a *fiber.App) {
	a.Use("/media/", static.New(MediaDir(), static.Config{
		Browse: false,
		// кэш обработчиков файлов сильно сокращён: аватары заменяются/удаляются,
		// и устаревшая отдача должна исчезать быстро
		CacheDuration: time.Second,
	}))
}
