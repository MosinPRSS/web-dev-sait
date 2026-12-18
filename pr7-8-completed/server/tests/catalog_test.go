package test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func catalogAdminToken(t *testing.T) string {
	t.Helper()
	return loginToken(t, "admin@material-express.ru", "admin123")
}

func sellerToken(t *testing.T) string {
	t.Helper()
	return loginToken(t, "seller@material-express.ru", "seller123")
}

func TestPublicCatalog(t *testing.T) {
	app := fiberApp()

	// список категорий
	resp, cats := testJSONArr(t, app, "/api/categories", "")
	if resp.StatusCode != fiber.StatusOK || len(cats) < 2 {
		t.Fatalf("categories list failed: HTTP %d, count=%d", resp.StatusCode, len(cats))
	}

	// товары категории через slug-фильтр
	resp, products := testJSONArr(t, app, "/api/products?category=instrumenty", "")
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("products by category failed: HTTP %d", resp.StatusCode)
	}
	instrumentyCount := len(products)
	if instrumentyCount < 2 {
		t.Fatalf("catalog by category instrumenty: got %d products", instrumentyCount)
	}

	// поиск по латинскому бренду (LOWER в SQLite не преобразует кириллицу,
	// поэтому серверный поиск тестируем только по ASCII)
	resp, products = testJSONArr(t, app, "/api/products?q=Grohe", "")
	if len(products) != 1 {
		t.Errorf("search by brand found %d, want 1", len(products))
	}

	// товар по ID и по slug (клиент навигирует по slug)
	resp, product1 := testJSON(t, app, http.MethodGet, "/api/products/1", "", nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("GET product by ID: HTTP %d", resp.StatusCode)
	}
	slug1, _ := product1["slug"].(string)
	if slug1 == "" {
		t.Fatal("product 1 has no slug")
	}
	resp, product2 := testJSON(t, app, http.MethodGet, "/api/products/"+slug1, "", nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("GET product by %q: HTTP %d", slug1, resp.StatusCode)
	}
	if product2["ID"] != product1["ID"] {
		t.Errorf("lookup by slug returned product %v, want ID %v", product2["ID"], product1["ID"])
	}

	// чужой категории нет - 404 (ErrorResponse, не массив)
	resp, _ = testJSON(t, app, http.MethodGet, "/api/products?category=no-such-category", "", nil)
	if resp.StatusCode != fiber.StatusNotFound {
		t.Errorf("unknown category: status = %d, want 404", resp.StatusCode)
	}
}

func TestProductCreateAsRoles(t *testing.T) {
	app := fiberApp()
	adminAdmin := catalogAdminToken(t)
	sell := sellerToken(t)
	categoryID := categoryIDBySlug(t)

	input := map[string]any{
		"name":        "Перфоратор Bosch GBH 2-26",
		"description": "Профессиональный перфоратор SDS-plus",
		"price":       14990.5,
		"unit":        "шт.",
		"brand":       "Bosch",
		"stock":       5,
		"category_id": categoryID,
		"attrs": []map[string]string{
			{"name": "Мощность", "value": "800 Вт"},
			{"name": "Энергия удара", "value": "2.7 Дж"},
		},
	}

	// покупатель не может создавать
	buyer := loginToken(t, "buyer.e2e@example.ru", "password123")
	resp, out := testJSON(t, app, http.MethodPost, "/api/products", buyer, input)
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("buyer create product: status = %d, want 403 (%v)", resp.StatusCode, out)
	}

	// продавец может
	resp, out = testJSON(t, app, http.MethodPost, "/api/products", sell, input)
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("seller create product failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	product := out
	if product["name"] != input["name"] {
		t.Fatalf("created wrong product: %v", product)
	}
	if product["in_stock"] != true {
		t.Error("in_stock should be true for stock > 0")
	}
	attrs, _ := product["attrs"].([]any)
	if len(attrs) != 2 {
		t.Errorf("attrs not created: %d", len(attrs))
	}
	id := uint(product["ID"].(float64))

	// без roles: админ видит товар, продублированный slug даёт 409
	resp, _ = testJSON(t, app, http.MethodPost, "/api/products", adminAdmin, input)
	if resp.StatusCode != fiber.StatusConflict {
		t.Errorf("duplicate slug: status = %d, want 409", resp.StatusCode)
	}

	// ошибка валидации: отрицательная цена
	bad := map[string]any{"name": "Плохой товар", "price": -5, "category_id": categoryID}
	resp, _ = testJSON(t, app, http.MethodPost, "/api/products", adminAdmin, bad)
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("negative price: status = %d, want 400", resp.StatusCode)
	}

	// неизвестная категория
	badCat := map[string]any{"name": "Хороший товар", "category_id": 999999}
	resp, _ = testJSON(t, app, http.MethodPost, "/api/products", adminAdmin, badCat)
	if resp.StatusCode != fiber.StatusNotFound {
		t.Errorf("unknown category: status = %d, want 404", resp.StatusCode)
	}

	// удаление - титульная очистка данных
	resp, out = testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/products/%d", id), adminAdmin, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("DELETE product failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	resp, _ = testJSON(t, app, http.MethodGet, fmt.Sprintf("/api/products/%d", id), "", nil)
	if resp.StatusCode != fiber.StatusNotFound {
		t.Errorf("GET deleted product: status = %d, want 404", resp.StatusCode)
	}
}

func TestProductUpdatePartial(t *testing.T) {
	app := fiberApp()
	token := catalogAdminToken(t)

	// создаём товар
	categoryID := categoryIDBySlug(t)
	resp, out := testJSON(t, app, http.MethodPost, "/api/products", token, map[string]any{
		"name":        "Лобзик TEST PARTIAL",
		"price":       3199,
		"stock":       3,
		"category_id": categoryID,
		"attrs": []map[string]string{
			{"name": "Мощность", "value": "600 Вт"},
		},
	})
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("create failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	id := uint(out["ID"].(float64))

	// частичное обновление: только цена и остаток - name должен остаться
	resp, out = testJSON(t, app, http.MethodPut, fmt.Sprintf("/api/products/%d", id), token, map[string]any{
		"price": 2999,
		"stock": 4,
	})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("update failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	if out["name"] != "Лобзик TEST PARTIAL" {
		t.Errorf("name should not change: %v", out["name"])
	}
	if out["price"] != 2999.0 {
		t.Errorf("price not updated: %v", out["price"])
	}
	if out["stock"] != 4.0 {
		t.Errorf("stock not updated: %v", out["stock"])
	}

	// обновление attrs заменяет целиком
	resp, out = testJSON(t, app, http.MethodPut, fmt.Sprintf("/api/products/%d", id), token, map[string]any{
		"attrs": []map[string]string{{"name": "Вес", "value": "2.5 кг"}},
	})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("attr update failed: HTTP %d", resp.StatusCode)
	}
	attrs, _ := out["attrs"].([]any)
	if len(attrs) != 1 {
		t.Fatalf("attrs not replaced: %d", len(attrs))
	}
	attr, _ := attrs[0].(map[string]any)
	if attr["name"] != "Вес" {
		t.Errorf("attr not replaced: %v", attr)
	}

	// продавец обновляет тоже мог бы -> но у него это не admin... проверим 403 для покупателя
	buyer := loginToken(t, "buyer.e2e@example.ru", "password123")
	resp, _ = testJSON(t, app, http.MethodPut, fmt.Sprintf("/api/products/%d", id), buyer, map[string]any{"price": 1})
	if resp.StatusCode != fiber.StatusForbidden {
		t.Errorf("buyer update: status = %d, want 403", resp.StatusCode)
	}

	// подчищаем
	testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/products/%d", id), token, nil)
}

func TestCategoriesCRUD(t *testing.T) {
	app := fiberApp()
	token := catalogAdminToken(t)
	sell := sellerToken(t)
	buyer := loginToken(t, "buyer.e2e@example.ru", "password123")

	// создание с автослагом
	resp, out := testJSON(t, app, http.MethodPost, "/api/categories", token, map[string]string{
		"name": "Краски и лаки TEST",
	})
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("create category failed: HTTP %d, body=%v", resp.StatusCode, out)
	}
	slug, _ := out["slug"].(string)
	if slug == "" || slug == "Краски и лаки TEST" {
		t.Errorf("slug should be generated: %q", slug)
	}
	id := uint(out["ID"].(float64))

	// роль: seller - 403, buyer - 403
	resp, _ = testJSON(t, app, http.MethodPost, "/api/categories", sell, map[string]string{"name": "Категория ТЕСТ SOLDIER"})
	if resp.StatusCode != fiber.StatusForbidden {
		t.Errorf("seller create category: status = %d, want 403", resp.StatusCode)
	}
	resp, _ = testJSON(t, app, http.MethodPost, "/api/categories", buyer, map[string]string{"name": "Категория TEST BUYER"})
	if resp.StatusCode != fiber.StatusForbidden {
		t.Errorf("buyer create category: status = %d, want 403", resp.StatusCode)
	}

	// дубликат имени
	resp, _ = testJSON(t, app, http.MethodPost, "/api/categories", token, map[string]string{"name": "Краски и лаки TEST"})
	if resp.StatusCode != fiber.StatusConflict {
		t.Errorf("duplicate name: status = %d, want 409", resp.StatusCode)
	}

	// обновление
	resp, out = testJSON(t, app, http.MethodPut, fmt.Sprintf("/api/categories/%d", id), token, map[string]string{
		"description": "Лаки и краски для дома",
	})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("update category failed: HTTP %d", resp.StatusCode)
	}
	if out["description"] != "Лаки и краски для дома" {
		t.Errorf("description not updated: %v", out["description"])
	}

	// категория без товаров может быть удалена
	resp, out = testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/categories/%d", id), token, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("delete category failed: HTTP %d, body=%v", resp.StatusCode, out)
	}

	// категория с товаром не удаляется (instrumenty содержит товары)
	instrumentyID := categoryIDBySlug(t)
	resp, _ = testJSON(t, app, http.MethodDelete, fmt.Sprintf("/api/categories/%d", instrumentyID), token, nil)
	if resp.StatusCode != fiber.StatusConflict {
		t.Errorf("delete non-empty category: status = %d, want 409", resp.StatusCode)
	}
}

func TestCategoryProtection(t *testing.T) {
	app := fiberApp()
	buyer := loginToken(t, "buyer.e2e@example.ru", "password123")

	resp, _ := testJSON(t, app, http.MethodDelete, "/api/categories/1", buyer, nil)
	if resp.StatusCode != fiber.StatusForbidden {
		t.Errorf("buyer delete category: status = %d, want 403", resp.StatusCode)
	}
	resp, _ = testJSON(t, app, http.MethodPut, "/api/categories/1", buyer, map[string]string{"name": "Взломано"})
	if resp.StatusCode != fiber.StatusForbidden {
		t.Errorf("buyer update category: status = %d, want 403", resp.StatusCode)
	}
}

// categoryIDBySlug - ID категории "Инструменты"
func categoryIDBySlug(t *testing.T) uint {
	t.Helper()

	resp, cats := testJSONArr(t, fiberApp(), "/api/categories", "")
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("categories list failed: HTTP %d", resp.StatusCode)
	}
	for _, raw := range cats {
		cat, _ := raw.(map[string]any)
		if cat["slug"] == "instrumenty" {
			return uint(cat["ID"].(float64))
		}
	}
	t.Fatal("category instrumenty not found")
	return 0
}
