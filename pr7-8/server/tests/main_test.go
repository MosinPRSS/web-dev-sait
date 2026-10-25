package test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	freesqlite "github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"web_dev/db"
	"web_dev/models"
	"web_dev/router"
)

// TestMain - штатный контекст тестов: in-memory БД (SQLite, без CGO),
// автозеё миграции + первичные данные, подмена db.DBConn.
func TestMain(m *testing.M) {
	mediaDir, err := os.MkdirTemp("", "media-test")
	if err != nil {
		panic(err)
	}
	os.Setenv("MEDIA_DIR", mediaDir)

	gormDB, err := gorm.Open(freesqlite.Open("file::memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		panic(err)
	}
	if err := gormDB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Product{},
		&models.Attr{},
		&models.Cart{},
		&models.CartItem{},
		&models.Image{},
		&models.UserImage{},
		&models.ProductImage{},
		&models.Favorite{},
	); err != nil {
		panic(err)
	}

	seedTestData(gormDB)
	db.DBConn = gormDB

	code := m.Run()

	db.DBConn = nil
	os.RemoveAll(mediaDir)
	os.Exit(code)
}

// seedTestData - админ, пользователь и староварiony каталог для тестов
func seedTestData(gormDB *gorm.DB) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.MinCost)
	admin := &models.User{
		Name:     "_ROOT", // вспомогательный тестовый админ
		Email:    "admin@material-express.ru",
		Password: string(hash),
		Role:     "admin",
		Cart:     &models.Cart{},
	}
	if err := gormDB.Create(admin).Error; err != nil {
		panic(err)
	}

	seller, _ := bcrypt.GenerateFromPassword([]byte("seller123"), bcrypt.MinCost)
	if err := gormDB.Create(&models.User{
		Name:     "ПРОДАВЕЦ",
		Email:    "seller@material-express.ru",
		Password: string(seller),
		Role:     "seller",
		Cart:     &models.Cart{},
	}).Error; err != nil {
		panic(err)
	}

	category := &models.Category{Name: "Инструменты", Slug: "instrumenty"}
	if err := gormDB.Create(category).Error; err != nil {
		panic(err)
	}
	santeh := &models.Category{Name: "Сантехника", Slug: "santehnika"}
	if err := gormDB.Create(santeh).Error; err != nil {
		panic(err)
	}

	products := []*models.Product{
		{
			Name: "Пила циркулярная Stavr ПДЭ-235/2100", Slug: "pila-test", Price: 6199,
			Unit: "шт.", Brand: "Stavr", InStock: true, Stock: 10, CategoryID: &category.ID,
			Attrs: []models.Attr{{Name: "Мощность", Value: "2100 Вт"}},
		},
		{
			Name: "Смеситель Grohe Eurosmart", Slug: "smesitel-test", Price: 7990,
			Unit: "шт.", Brand: "Grohe", InStock: true, Stock: 25, CategoryID: &santeh.ID,
		},
		{
			Name: "Окно ПВХ TEST OUT OF STOCK", Slug: "okno-out-of-stock-test", Price: 12500,
			Unit: "шт.", InStock: false, Stock: 0, CategoryID: &category.ID,
		},
	}
	for _, p := range products {
		if err := gormDB.Create(p).Error; err != nil {
			panic(err)
		}
	}
}

// testJSON - запрос, ответ которого обязан быть JSON-объектом
func testJSON(t *testing.T, app *fiber.App, method, url, token string, body any) (*http.Response, map[string]any) {
	t.Helper()

	resp, raw := testRequest(t, app, method, url, token, body)

	out := map[string]any{}
	if len(raw) > 0 && strings.Contains(resp.Header.Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("%s %s: response is not valid JSON object: %v, body=%s", method, url, err, raw)
		}
	}
	return resp, out
}

// unmarshal - разбор сырого JSON-ответа в структуру
func unmarshal(t *testing.T, raw []byte, out any) {
	t.Helper()
	if err := json.Unmarshal(raw, out); err != nil {
		t.Fatalf("unmarshal: %v, body=%s", err, raw)
	}
}

// testJSONArr - запрос, ответ которого обязан быть JSON-массивом
func testJSONArr(t *testing.T, app *fiber.App, url, token string) (*http.Response, []any) {
	t.Helper()

	resp, raw := testRequest(t, app, http.MethodGet, url, token, nil)

	var out []any
	if len(raw) > 0 && strings.Contains(resp.Header.Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("GET %s: response is not valid JSON array: %v, body=%s", url, err, raw)
		}
	}
	return resp, out
}

// testRequest - базовый выполнятель запросов с JSON-телом и опциональным токеном
func testRequest(t *testing.T, app *fiber.App, method, url, token string, body any) (*http.Response, []byte) {
	t.Helper()

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = strings.NewReader(string(raw))
	}

	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return appRequestRaw(t, app, req)
}

func appRequestRaw(t *testing.T, app *fiber.App, req *http.Request) (*http.Response, []byte) {
	t.Helper()
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", req.Method, req.URL, err)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp, raw
}

// registerFreshUser - регистрирует уникального пользователя, возвращает его JWT
func registerFreshUser(t *testing.T, email string) string {
	t.Helper()

	app := fiberApp()
	resp, out := testJSON(t, app, http.MethodPost, "/api/user/register", "", map[string]string{
		"name":     "Тестовый Пользователь",
		"email":    email,
		"password": "password123",
	})
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("register %s failed: HTTP %d, body=%v", email, resp.StatusCode, out)
	}
	token, _ := out["token"].(string)
	if token == "" {
		t.Fatalf("register %s: response missing token", email)
	}
	return token
}

// loginToken - логин указанным пользователем, возвращает JWT
func loginToken(t *testing.T, email, password string) string {
	t.Helper()
	resp, out := testJSON(t, fiberApp(), http.MethodPost, "/api/user/login", "", map[string]string{
		"email":    email,
		"password": password,
	})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("login %s failed: HTTP %d, body=%v", email, resp.StatusCode, out)
	}
	token, _ := out["token"].(string)
	if token == "" {
		t.Fatalf("login response missing token: %v", out)
	}
	return token
}

// fiberApp - приложение с тем же конфигом, что и main.go
func fiberApp() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: router.ErrorHandler,
	})
	router.Router(app)
	return app
}

// makeTestImageBytes - сгенерированное изображение для multipart-выгрузки
func makeTestImageBytes(t *testing.T, format string, w, h int) []byte {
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
