package test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestFavoritesFlow(t *testing.T) {
	app := fiberApp()
	token := loginToken(t, "admin@material-express.ru", "admin123")
	pilaID := productIDBySlug(t, "pila-test")

	// пока список пуст
	resp, favs := testJSONArr(t, app, "/api/user/me/favorites", token)
	if resp.StatusCode != fiber.StatusOK || len(favs) != 0 {
		t.Fatalf("fresh favorites should be empty: HTTP %d, len=%d", resp.StatusCode, len(favs))
	}

	// добавляем (сначала другой товар, чтобы ID записи избранного не совпал
	// с product.id - иначе старый баг "удаление по primary key" проходит случайно)
	smesitelID := productIDBySlug(t, "smesitel-test")
	resp, out := testJSON(t, app, http.MethodPost, "/api/user/me/favorites", token, map[string]any{
		"product_id": smesitelID,
	})
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("add favorite failed: HTTP %d, body=%v", resp.StatusCode, out)
	}

	// добавляем пилу
	resp, out = testJSON(t, app, http.MethodPost, "/api/user/me/favorites", token, map[string]any{
		"product_id": pilaID,
	})
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("add favorite failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	product, _ := out["product"].(map[string]any)
	if product == nil || product["slug"] != "pila-test" {
		t.Fatalf("favorite product not preloaded: %v", out["product"])
	}

	// повторное добавление идемпотентно (таблица уникальна по паре)
	resp, out = testJSON(t, app, http.MethodPost, "/api/user/me/favorites", token, map[string]any{
		"product_id": pilaID,
	})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("idempotent add: status = %d, want 200", resp.StatusCode)
	}
	_, favs = testJSONArr(t, app, "/api/user/me/favorites", token)
	if len(favs) != 2 {
		t.Fatalf("expected 2 favorites (smesitel + pila), got %d", len(favs))
	}

	// удаление пилы - в списке должен остаться только смеситель
	resp, out = testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/user/me/favorites/%d", pilaID), token, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("delete favorite failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	_, favs = testJSONArr(t, app, "/api/user/me/favorites", token)
	if len(favs) != 1 {
		t.Fatalf("expected 1 favorite left, got %d", len(favs))
	}
	left, _ := favs[0].(map[string]any)
	if leftProduct, _ := left["product"].(map[string]any); leftProduct["slug"] != "smesitel-test" {
		t.Errorf("wrong favorite left after delete: %v", leftProduct)
	}

	// удаление отсутствующего -> 404
	resp, _ = testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/user/me/favorites/%d", pilaID), token, nil)
	if resp.StatusCode != fiber.StatusNotFound {
		t.Errorf("double delete favorite: status = %d, want 404", resp.StatusCode)
	}
}

func TestFavoritesValidation(t *testing.T) {
	app := fiberApp()
	token := loginToken(t, "admin@material-express.ru", "admin123")

	// неизвестный товар
	resp, _ := testJSON(t, app, http.MethodPost, "/api/user/me/favorites", token, map[string]any{
		"product_id": 999999,
	})
	if resp.StatusCode != fiber.StatusNotFound {
		t.Errorf("unknown product: status = %d, want 404", resp.StatusCode)
	}

	// пустое тело
	resp, _ = testJSON(t, app, http.MethodPost, "/api/user/me/favorites", token, map[string]any{})
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("missing product_id: status = %d, want 400", resp.StatusCode)
	}
}
