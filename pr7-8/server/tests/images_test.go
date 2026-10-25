package test

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"web_dev/modules/media"

	"github.com/gofiber/fiber/v3"
)

// makeMultipartBody - multipart/form-data с полем "file"; телом запроса
// пользуются ровно один раз, поэтому функция вызывается перед каждым запросом
func makeMultipartBody(t *testing.T, filename string, content []byte) (contentType string, body *bytes.Buffer) {
	t.Helper()

	buf := &bytes.Buffer{}
	writer := multipart.NewWriter(buf)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write file part: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close: %v", err)
	}
	return writer.FormDataContentType(), buf
}

// uploadProductImage - POST /api/products/:id/images с файлом
func uploadProductImage(t *testing.T, token string, productID uint, filename string, content []byte) (*http.Response, []byte) {
	t.Helper()

	contentType, body := makeMultipartBody(t, filename, content)
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/products/%d/images", productID), body)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer "+token)

	return appRequestRaw(t, fiberApp(), req)
}

func TestProductImageUploadAndDelete(t *testing.T) {
	app := fiberApp()
	token := catalogAdminToken(t)
	categoryID := categoryIDBySlug(t)

	// создаём целевой товар
	resp, out := testJSON(t, app, http.MethodPost, "/api/products", token, map[string]any{
		"name":        "Дрель TEST IMAGE",
		"price":       5000,
		"stock":       2,
		"category_id": categoryID,
	})
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("setup product failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	productID := uint(out["ID"].(float64))

	// первая загрузка становится главной
	resp, raw := uploadProductImage(t, token, productID, "photo1.png", makeTestImageBytes(t, "png", 120, 90))
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("upload failed: HTTP %d, body=%s", resp.StatusCode, raw)
	}
	firstImage := map[string]any{}
	unmarshal(t, raw, &firstImage)
	if firstImage["is_primary"] != true {
		t.Errorf("first image should be primary: %v", firstImage["is_primary"])
	}
	if firstImage["width"] != 120.0 || firstImage["height"] != 90.0 {
		t.Errorf("wrong dimensions: %v", firstImage)
	}
	filename, _ := firstImage["filename"].(string)
	filepathUsed, _ := firstImage["filepath"].(string)
	if filename == "" || filepathUsed == "" {
		t.Fatalf("image fields missing: %v", firstImage)
	}

	// файл хранится на диске в MEDIA_DIR/products
	local := filepath.Join(media.MediaDir(), media.DirProducts, filename)
	if _, err := os.Stat(local); err != nil {
		t.Fatalf("image file not stored: %v", err)
	}

	// вторая загрузка (jpeg) не является главной
	resp, raw = uploadProductImage(t, token, productID, "photo2.jpg", makeTestImageBytes(t, "jpeg", 200, 100))
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("second upload failed: HTTP %d, body=%s", resp.StatusCode, raw)
	}
	secondImage := map[string]any{}
	unmarshal(t, raw, &secondImage)
	if secondImage["is_primary"] != false {
		t.Errorf("second image should not be primary: %v", secondImage["is_primary"])
	}

	// товар через публичный каталог отдаёт оба фото
	resp, productOut := testJSON(t, app, http.MethodGet, fmt.Sprintf("/api/products/%d", productID), "", nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("GET product failed: HTTP %d", resp.StatusCode)
	}
	images, _ := productOut["images"].([]any)
	if len(images) != 2 {
		t.Fatalf("product images = %d, want 2", len(images))
	}

	// удаление второго фото -> файл удаляется с диска
	secondImageID := uint(secondImage["ID"].(float64))
	secondFilename, _ := secondImage["filename"].(string)
	resp, out = testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/products/%d/images/%d", productID, secondImageID), token, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("delete image failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	if _, err := os.Stat(filepath.Join(media.MediaDir(), media.DirProducts, secondFilename)); !os.IsNotExist(err) {
		t.Error("deleted image file should be removed from disk")
	}

	// повторное удаление - 404
	resp, _ = testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/products/%d/images/%d", productID, secondImageID), token, nil)
	if resp.StatusCode != fiber.StatusNotFound {
		t.Errorf("double delete: status = %d, want 404", resp.StatusCode)
	}

	// мусор вместо картинки - 415
	resp, _ = uploadProductImage(t, token, productID, "garbage.png", []byte("this is definitely not an image"))
	if resp.StatusCode != fiber.StatusUnsupportedMediaType {
		t.Errorf("garbage upload: status = %d, want 415", resp.StatusCode)
	}

	// без файла - 400
	resp, out = testJSON(t, app, http.MethodPost, fmt.Sprintf("/api/products/%d", productID)+"/images", token, nil)
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("no file upload: status = %d, want 400 (%v)", resp.StatusCode, out)
	}

	// неизвестный товар - 404
	resp, _ = uploadProductImage(t, token, 999999, "a.png", makeTestImageBytes(t, "png", 10, 10))
	if resp.StatusCode != fiber.StatusNotFound {
		t.Errorf("unknown product upload: status = %d, want 404", resp.StatusCode)
	}

	// подчищаем товар вместе с бонусными фото
	testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/products/%d", productID), token, nil)
}

func TestProductImageRoles(t *testing.T) {
	app := fiberApp()
	buyer := loginToken(t, "buyer.e2e@example.ru", "password123")
	sell := sellerToken(t)
	adminToken := catalogAdminToken(t)
	categoryID := categoryIDBySlug(t)

	// товар создаёт админ
	resp, out := testJSON(t, app, http.MethodPost, "/api/products", adminToken, map[string]any{
		"name":        "Струбцина TEST ROLES",
		"price":       500,
		"stock":       1,
		"category_id": categoryID,
	})
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("setup failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	productID := uint(out["ID"].(float64))

	// покупатель не может загрузить фото
	resp, _ = uploadProductImage(t, buyer, productID, "a.png", makeTestImageBytes(t, "png", 10, 10))
	if resp.StatusCode != fiber.StatusForbidden {
		t.Errorf("buyer upload image: status = %d, want 403", resp.StatusCode)
	}

	// продавец может
	resp, raw := uploadProductImage(t, sell, productID, "b.png", makeTestImageBytes(t, "png", 20, 20))
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("seller upload failed: HTTP %d, body=%s", resp.StatusCode, raw)
	}

	// продавец может удалить
	img := map[string]any{}
	unmarshal(t, raw, &img)
	imageID := uint(img["ID"].(float64))
	resp, out = testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/products/%d/images/%d", productID, imageID), sell, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("seller delete image failed: HTTP %d, body=%v", resp.StatusCode, out)
	}

	// покупатель не может удалить товар
	resp, _ = testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/products/%d", productID), buyer, nil)
	if resp.StatusCode != fiber.StatusForbidden {
		t.Errorf("buyer delete product: status = %d, want 403", resp.StatusCode)
	}

	testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/products/%d", productID), adminToken, nil)
}
