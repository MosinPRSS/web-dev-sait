package test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestRegisterAndProfile(t *testing.T) {
	app := fiberApp()

	// регистрация нового пользователя
	resp, out := testJSON(t, app, http.MethodPost, "/api/user/register", "", map[string]string{
		"name":     "Тестовый Покупатель",
		"email":    "buyer.e2e@example.ru",
		"password": "password123",
	})
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("register failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	token, _ := out["token"].(string)
	if token == "" {
		t.Fatal("register response missing token")
	}
	user, _ := out["user"].(map[string]any)
	if user["email"] != "buyer.e2e@example.ru" {
		t.Errorf("register returned wrong email: %v", user["email"])
	}
	if user["password"] != nil {
		t.Error("register response leaks password hash")
	}

	// JWT работает: /api/user/me
	resp, out = testJSON(t, app, http.MethodGet, "/api/user/me", token, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("GET /me failed: HTTP %d", resp.StatusCode)
	}
	if out["role"] != "buyer" {
		t.Errorf("role = %v, want buyer", out["role"])
	}
	cart, ok := out["cart"].(map[string]any)
	if !ok {
		t.Fatal("GET /me: cart is not preloaded")
	}

	// обновление профиля
	resp, out = testJSON(t, app, http.MethodPut, "/api/user/me", token, map[string]string{
		"name": "Иван Обновлённый",
	})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("PUT /me failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	if out["name"] != "Иван Обновлённый" {
		t.Errorf("name not updated: %v", out["name"])
	}
	_ = cart
}

func TestRegisterValidation(t *testing.T) {
	app := fiberApp()

	cases := []struct {
		name   string
		body   map[string]string
		status int
	}{
		{"short name", map[string]string{"name": "Я", "email": "a@b.ru", "password": "secret123"}, fiber.StatusBadRequest},
		{"bad email", map[string]string{"name": "Имя", "email": "not-an-email", "password": "secret123"}, fiber.StatusBadRequest},
		{"short password", map[string]string{"name": "Имя", "email": "a@b.ru", "password": "123"}, fiber.StatusBadRequest},
	}
	for _, tc := range cases {
		resp, out := testJSON(t, app, http.MethodPost, "/api/user/register", "", tc.body)
		if resp.StatusCode != tc.status {
			t.Errorf("%s: status = %d, want %d (%v)", tc.name, resp.StatusCode, tc.status, out)
		}
	}

	// дубликат email
	dup := map[string]string{"name": "Имя", "email": "buyer.e2e@example.ru", "password": "secret123"}
	if resp, _ := testJSON(t, app, http.MethodPost, "/api/user/register", "", dup); resp.StatusCode != fiber.StatusConflict {
		t.Errorf("duplicate email: status = %d, want 409", resp.StatusCode)
	}
}

func TestLogin(t *testing.T) {
	app := fiberApp()

	// админ из сидов
	resp, out := testJSON(t, app, http.MethodPost, "/api/user/login", "", map[string]string{
		"email":    "admin@material-express.ru",
		"password": "admin123",
	})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("admin login failed: HTTP %d", resp.StatusCode)
	}
	if out["token"] == "" {
		t.Fatal("login response missing token")
	}

	// неверный пароль
	resp, out = testJSON(t, app, http.MethodPost, "/api/user/login", "", map[string]string{
		"email":    "admin@material-express.ru",
		"password": "wrong-password",
	})
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Errorf("wrong password: status = %d, want 401", resp.StatusCode)
	}
	if msg, _ := out["error"].(string); msg != "incorrect email or password" {
		t.Errorf("anti-enumeration message = %q", msg)
	}

	// несуществующий email - такой же ответ, как у неверного пароля
	resp, out = testJSON(t, app, http.MethodPost, "/api/user/login", "", map[string]string{
		"email":    "nobody@example.ru",
		"password": "somepassword",
	})
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Errorf("unknown email: status = %d, want 401", resp.StatusCode)
	}
	if msg, _ := out["error"].(string); msg != "incorrect email or password" {
		t.Error("unknown email should respond identically to wrong password")
	}
}

func TestProtectedEndpointsRequireJWT(t *testing.T) {
	app := fiberApp()

	cases := []struct{ method, url string }{
		{http.MethodGet, "/api/user/me"},
		{http.MethodGet, "/api/user/me/cart"},
		{http.MethodPost, "/api/user/me/cart/items"},
		{http.MethodGet, "/api/user/me/favorites"},
		{http.MethodPost, "/api/user/me/avatar"},
		{http.MethodPost, "/api/products"},
	}
	for _, tc := range cases {
		resp, out := testJSON(t, app, tc.method, tc.url, "", nil)
		if resp.StatusCode != fiber.StatusUnauthorized {
			t.Errorf("%s %s without token: status = %d, want 401 (%v)", tc.method, tc.url, resp.StatusCode, out)
		}
	}

	// мусорный токен
	resp, _ := testJSON(t, app, http.MethodGet, "/api/user/me", "spoiled.token.value", nil)
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Errorf("spoiled token: status = %d, want 401", resp.StatusCode)
	}
}

func TestDeleteAccount(t *testing.T) {
	app := fiberApp()

	// регистрируем и тут же удаляем аккаунт
	resp, out := testJSON(t, app, http.MethodPost, "/api/user/register", "", map[string]string{
		"name":     "Одноразовый Пользователь",
		"email":    "disposable@example.ru",
		"password": "password123",
	})
	resp = nil
	token, _ := out["token"].(string)
	if token == "" {
		t.Fatal("register response missing token")
	}
	token = strings.TrimSpace(token)

	resp, out = testJSON(t, app, http.MethodDelete, "/api/user/me", token, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("DELETE /me failed: HTTP %d, body=%v", resp.StatusCode, out)
	}

	// после удаления профиль недоступен…
	resp, _ = testJSON(t, app, http.MethodGet, "/api/user/me", token, nil)
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Errorf("GET /me after deletion: status = %d, want 401", resp.StatusCode)
	}

	// …и вход больше невозможен
	resp, _ = testJSON(t, app, http.MethodPost, "/api/user/login", "", map[string]string{
		"email":    "disposable@example.ru",
		"password": "password123",
	})
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Errorf("login after deletion: status = %d, want 401", resp.StatusCode)
	}
}
