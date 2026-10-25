package test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"web_dev/router"

	"github.com/gofiber/fiber/v3"
)

func swaggerTestApp() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: router.ErrorHandler,
	})
	router.Router(app)
	return app
}

func requestApp(t *testing.T, app *fiber.App, method, url string) (*http.Response, []byte) {
	t.Helper()

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatalf("failed to build request: %v", err)
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, url, err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}
	return resp, body
}

func TestSwaggerUI(t *testing.T) {
	app := swaggerTestApp()

	resp, body := requestApp(t, app, http.MethodGet, "/swagger")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /swagger status = %d, want 200", resp.StatusCode)
	}
	if len(body) == 0 {
		t.Error("GET /swagger returned empty body")
	}
	if contentType := resp.Header.Get("Content-Type"); contentType != "text/html; charset=utf-8" {
		t.Errorf("GET /swagger content-type = %q, want text/html; charset=utf-8", contentType)
	}
}

func TestSwaggerOpenAPIDoc(t *testing.T) {
	app := swaggerTestApp()

	resp, body := requestApp(t, app, http.MethodGet, "/swagger/doc.json")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /swagger/doc.json status = %d, want 200", resp.StatusCode)
	}
	if contentType := resp.Header.Get("Content-Type"); contentType != "application/json; charset=utf-8" {
		t.Errorf("GET /swagger/doc.json content-type = %q, want application/json; charset=utf-8", contentType)
	}

	var spec struct {
		Swagger  string `json:"swagger"`
		BasePath string `json:"basePath"`
		Info     struct {
			Title string `json:"title"`
		} `json:"info"`
		Paths map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(body, &spec); err != nil {
		t.Fatalf("GET /swagger/doc.json is not valid JSON: %v", err)
	}
	if spec.Swagger != "2.0" {
		t.Errorf("spec swagger version = %q, want 2.0", spec.Swagger)
	}
	if spec.Info.Title != "Material Express API" {
		t.Errorf("spec title = %q, want Material Express API", spec.Info.Title)
	}
	if spec.BasePath != "/" {
		t.Errorf("spec basePath = %q, want /", spec.BasePath)
	}

	// все пользовательские роуты должны быть описаны в спецификации
	for _, path := range []string{
		"/health",
		"/api/user/register",
		"/api/user/login",
		"/api/user/me",
		"/api/user/me/cart",
	} {
		if _, ok := spec.Paths[path]; !ok {
			t.Errorf("spec is missing path %q", path)
		}
	}
}

// TestSwaggerUIStaticAssets - статика Swagger UI должна отдаваться локально,
// без внешнего CDN (адреса в index.html: /swagger/ui.css и /swagger/ui.js)
func TestSwaggerUIStaticAssets(t *testing.T) {
	app := swaggerTestApp()

	uiTests := []struct {
		name    string
		url     string
		content string
	}{
		{"css", "/swagger/ui.css", "text/css; charset=utf-8"},
		{"js", "/swagger/ui.js", "application/javascript; charset=utf-8"},
	}
	for _, tt := range uiTests {
		resp, body := requestApp(t, app, http.MethodGet, tt.url)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s status = %d, want 200", tt.url, resp.StatusCode)
		}
		if len(body) < 1000 {
			t.Errorf("GET %s body too small (%d bytes), asset seems truncated", tt.url, len(body))
		}
		if contentType := resp.Header.Get("Content-Type"); contentType != tt.content {
			t.Errorf("GET %s content-type = %q, want %q", tt.url, contentType, tt.content)
		}
	}

	// в index.html не должно остаться ссылок на unpkg
	_, html := requestApp(t, app, http.MethodGet, "/swagger")
	if strings.Contains(string(html), "unpkg.com") {
		t.Error("index.html still references external CDN (unpkg.com)")
	}
}

// TestUserRoutesRegistered - защищённые роуты должны работать (без JWT отвечают 401)
func TestUserRoutesRegistered(t *testing.T) {
	app := swaggerTestApp()

	if resp, _ := requestApp(t, app, http.MethodGet, "/api/user/me"); resp.StatusCode != fiber.StatusUnauthorized {
		t.Errorf("GET /api/user/me without token status = %d, want 401", resp.StatusCode)
	}
	if resp, _ := requestApp(t, app, http.MethodGet, "/api/user/me/cart"); resp.StatusCode != fiber.StatusUnauthorized {
		t.Errorf("GET /api/user/me/cart without token status = %d, want 401", resp.StatusCode)
	}
}

// TestErrorResponseFormat - ошибка должна приходить в JSON-формате {"error": "..."}
func TestErrorResponseFormat(t *testing.T) {
	app := swaggerTestApp()

	resp, body := requestApp(t, app, http.MethodGet, "/api/user/me")
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Errorf("GET /api/user/me without token status = %d, want 401", resp.StatusCode)
	}

	var errResp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &errResp); err != nil {
		t.Fatalf("error response is not JSON of expected shape: %v, body: %s", err, body)
	}
	if errResp.Error == "" {
		t.Errorf("error response missing 'error' field, body: %s", body)
	}
}
