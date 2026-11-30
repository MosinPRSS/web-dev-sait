package test

import (
	"fmt"
	"net/http"
	"testing"

	"web_dev/db"
	"web_dev/models"

	"github.com/gofiber/fiber/v3"
)

// productIDBySlug - ID товара из сидовых данных по slug
func productIDBySlug(t *testing.T, slug string) uint {
	t.Helper()

	var product models.Product
	if err := db.DBConn.Where("slug = ?", slug).First(&product).Error; err != nil {
		t.Fatalf("product %q not found in test DB: %v", slug, err)
	}
	return product.ID
}

// cartState - текущая корзина пользователя: map[productID]quantity
func cartState(t *testing.T, token string) (map[uint]float64, []any) {
	t.Helper()

	resp, out := testJSON(t, fiberApp(), http.MethodGet, "/api/user/me/cart", token, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("GET /me/cart failed: HTTP %d", resp.StatusCode)
	}
	items, _ := out["items"].([]any)
	state := map[uint]float64{}
	for _, raw := range items {
		item, _ := raw.(map[string]any)
		productID, _ := item["product_id"].(float64)
		quantity, _ := item["quantity"].(float64)
		state[uint(productID)] = quantity
	}
	return state, items
}

func TestCartAddMergeUpdateDelete(t *testing.T) {
	app := fiberApp()
	token := loginToken(t, "admin@material-express.ru", "admin123")
	pilaID := productIDBySlug(t, "pila-test")
	smesitelID := productIDBySlug(t, "smesitel-test")

	// добавляем пилу
	resp, out := testJSON(t, app, http.MethodPost, "/api/user/me/cart/items", token, map[string]any{
		"product_id": pilaID,
		"quantity":   1,
	})
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("add item failed: HTTP %d, body=%v", resp.StatusCode, out)
	}

	// тот же товар снова - количество суммируется (бизнес-правило)
	resp, out = testJSON(t, app, http.MethodPost, "/api/user/me/cart/items", token, map[string]any{
		"product_id": pilaID,
		"quantity":   2,
	})
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("merge add failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	state, _ := cartState(t, token)
	if state[pilaID] != 3 {
		t.Fatalf("same product should merge quantities: got %v, want 3", state[pilaID])
	}

	// второй товар отдельной позицией
	resp, _ = testJSON(t, app, http.MethodPost, "/api/user/me/cart/items", token, map[string]any{
		"product_id": smesitelID,
	})
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("add second item failed: HTTP %d", resp.StatusCode)
	}
	state, items := cartState(t, token)
	if state[pilaID] != 3 || state[smesitelID] != 1 {
		t.Fatalf("unexpected cart state: %v", state)
	}
	if len(items) != 2 {
		t.Errorf("cart positions = %d, want 2", len(items))
	}

	// обновление количества позиции
	itemID := itemIDByProduct(t, token, smesitelID)
	resp, out = testJSON(t, app, http.MethodPut, fmt.Sprintf("/api/user/me/cart/items/%d", itemID), token, map[string]any{
		"quantity": 4,
	})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("PUT cart item failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	state, _ = cartState(t, token)
	if state[smesitelID] != 4 {
		t.Fatalf("quantity not updated: %v", state[smesitelID])
	}

	// превышение остатка (smesitel: stock=25)
	resp, out = testJSON(t, app, http.MethodPut, fmt.Sprintf("/api/user/me/cart/items/%d", itemID), token, map[string]any{
		"quantity": 26,
	})
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("stock overflow: status = %d, want 400 (%v)", resp.StatusCode, out)
	}

	// удаление позиции
	resp, out = testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/user/me/cart/items/%d", itemID), token, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("DELETE cart item failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	state, _ = cartState(t, token)
	if _, ok := state[smesitelID]; ok {
		t.Error("item should be removed from cart")
	}

	// повторное удаление - 404
	resp, _ = testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/user/me/cart/items/%d", itemID), token, nil)
	if resp.StatusCode != fiber.StatusNotFound {
		t.Errorf("double delete item: status = %d, want 404", resp.StatusCode)
	}
}

func TestCartStockAndErrors(t *testing.T) {
	app := fiberApp()
	token := loginToken(t, "admin@material-express.ru", "admin123")
	outOfStockID := productIDBySlug(t, "okno-out-of-stock-test")
	pilaID := productIDBySlug(t, "pila-test")

	// товар вне склада
	resp, out := testJSON(t, app, http.MethodPost, "/api/user/me/cart/items", token, map[string]any{
		"product_id": outOfStockID,
	})
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("out of stock add: status = %d, want 400 (%v)", resp.StatusCode, out)
	}

	// не найден товар
	resp, _ = testJSON(t, app, http.MethodPost, "/api/user/me/cart/items", token, map[string]any{
		"product_id": 999999,
	})
	if resp.StatusCode != fiber.StatusNotFound {
		t.Errorf("unknown product add: status = %d, want 404", resp.StatusCode)
	}

	// переполнение склада (pila: stock=10) при слиянии в существующей позиции
	// сначала добавляем 5, потом ещё 7 (итого 12 > 10)
	_, _ = testJSON(t, app, http.MethodPost, "/api/user/me/cart/items", token, map[string]any{
		"product_id": pilaID,
		"quantity":   5,
	})
	resp, out = testJSON(t, app, http.MethodPost, "/api/user/me/cart/items", token, map[string]any{
		"product_id": pilaID,
		"quantity":   7,
	})
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("stock overrun on merge: status = %d, want 400 (%v)", resp.StatusCode, out)
	}
}

func TestCartClearAndOwnership(t *testing.T) {
	// свежий пользователь: его корзина гарантированно пуста
	// (корзины админа/продавца могли быть затронуты другими тестами)
	ownerToken := registerFreshUser(t, "owner-cart@example.ru")
	app := fiberApp()
	admin := loginToken(t, "admin@material-express.ru", "admin123")
	pilaID := productIDBySlug(t, "pila-test")

	// пользователь наполняет корзину
	_, _ = testJSON(t, app, http.MethodPost, "/api/user/me/cart/items", ownerToken, map[string]any{"product_id": pilaID, "quantity": 2})
	state, items := cartState(t, ownerToken)
	if state[pilaID] != 2 {
		t.Fatalf("setup failed: %v", state)
	}
	itemID := itemIDByProduct(t, ownerToken, pilaID)

	// другой пользователь не может управлять чужой корзиной (позиция не в его корзине)
	resp, _ := testJSON(t, app, http.MethodPut, fmt.Sprintf("/api/user/me/cart/items/%d", itemID), admin, map[string]any{"quantity": 7})
	if resp.StatusCode != fiber.StatusNotFound {
		t.Errorf("foreign cart item update: status = %d, want 404", resp.StatusCode)
	}
	resp, _ = testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/user/me/cart/items/%d", itemID), admin, nil)
	if resp.StatusCode != fiber.StatusNotFound {
		t.Errorf("foreign cart item delete: status = %d, want 404", resp.StatusCode)
	}

	// очистка корзины
	resp, out := testJSON(t, app, http.MethodDelete, "/api/user/me/cart", ownerToken, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("clear cart failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	state, items = cartState(t, ownerToken)
	if len(items) != 0 || len(state) != 0 {
		t.Errorf("cart should be empty after clear: %v", items)
	}
}

// itemIDByProduct - ID позиции корзины по product_id
func itemIDByProduct(t *testing.T, token string, productID uint) uint {
	t.Helper()

	_, out := testJSON(t, fiberApp(), http.MethodGet, "/api/user/me/cart", token, nil)
	items, _ := out["items"].([]any)
	for _, raw := range items {
		item, _ := raw.(map[string]any)
		id, _ := item["product_id"].(float64)
		if uint(id) == productID {
			return uint(item["ID"].(float64))
		}
	}
	t.Fatalf("cart item for product %d not found", productID)
	return 0
}
