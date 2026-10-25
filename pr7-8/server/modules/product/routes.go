package product

import (
	"strconv"
	"strings"

	"web_dev/db"
	"web_dev/middleware"
	"web_dev/models"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// maxListLimit - limit for the product list
const (
	defaultListLimit = 50
	maxListLimit     = 100
)

// Routes - роуты каталога:
//
//	публичные (чтение) — GET /api/products, GET /api/products/:id, GET /api/categories
//	admin/seller       — CRUD товаров, фото товаров
//	admin              — CRUD категорий
func Routes(a *fiber.App) {
	h := a.Group("/api")

	// публичные: чтение каталога
	h.Get("/categories", ListCategories)
	h.Get("/products", ListProducts)
	h.Get("/products/:id", GetProduct)

	// admin + seller: управление товарами и их фото
	adminProducts := h.Group("/products", middleware.Protected(), middleware.RequireRole("admin", "seller"))
	adminProducts.Post("", CreateProduct)
	adminProducts.Put("/:id", UpdateProduct)
	adminProducts.Delete("/:id", DeleteProduct)
	adminProducts.Post("/:id/images", UploadProductImage)
	adminProducts.Delete("/:id/images/:imageId", DeleteProductImage)

	// admin: управление категориями
	adminCategories := h.Group("/categories", middleware.Protected(), middleware.RequireRole("admin"))
	adminCategories.Post("", CreateCategory)
	adminCategories.Put("/:id", UpdateCategory)
	adminCategories.Delete("/:id", DeleteCategory)
}

// ListCategories - GET /api/categories
//
// @Summary     List of categories
// @Description Lists all product categories.
// @Tags        catalog
// @Produce     json
// @Success     200 {array} models.Category "List of categories"
// @Failure     500 {object} user.ErrorResponse "Server error"
// @Router      /api/categories [get]
func ListCategories(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}
	var categories []models.Category
	if err := db.DBConn.Order("id").Find(&categories).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get categories")
	}
	return c.JSON(categories)
}

// ListProducts - GET /api/products
//
// @Summary     List of products
// @Description Products of the catalog with images and characteristics.
// @Description Filters: category=<category slug>, q=<search by name/brand>, limit=<up to 100>, default 50.
// @Tags        catalog
// @Produce     json
// @Param       category query string false "Product category slug (e.g. instrumenty)"
// @Param       q query string false "Search by name/brand"
// @Param       limit query integer false "Number of elements (1-100)"
// @Success     200 {array} models.Product "List of products"
// @Failure     404 {object} user.ErrorResponse "Category not found"
// @Failure     500 {object} user.ErrorResponse "Server error"
// @Router      /api/products [get]
func ListProducts(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}

	query := db.DBConn.
		Preload("Images").
		Preload("Attrs").
		Preload("Category").
		Order("id")

	if q := strings.TrimSpace(c.Query("q")); q != "" {
		needle := "%" + strings.ToLower(q) + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(brand) LIKE ?", needle, needle)
	}

	if slug := strings.TrimSpace(c.Query("category")); slug != "" {
		var category models.Category
		err := db.DBConn.Where("slug = ?", slug).First(&category).Error
		switch {
		case err == gorm.ErrRecordNotFound:
			return fiber.NewError(fiber.StatusNotFound, "category not found")
		case err != nil:
			return fiber.NewError(fiber.StatusInternalServerError, "failed to get category")
		}
		query = query.Where("category_id = ?", category.ID)
	}

	limit, parseErr := strconv.Atoi(c.Query("limit"))
	if parseErr != nil {
		limit = defaultListLimit
	}
	switch {
	case limit <= 0:
		limit = defaultListLimit
	case limit > maxListLimit:
		limit = maxListLimit
	}
	query = query.Limit(limit)

	var products []models.Product
	if err := query.Find(&products).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get products")
	}
	return c.JSON(products)
}

// GetProduct - GET /api/products/:id
//
// @Summary     Product detail
// @Description Product by ID or slug: images, characteristics, category.
// @Tags        catalog
// @Produce     json
// @Param       id path string true "Product ID or slug" example(pila-stavr-pde-195-1200)
// @Success     200 {object} models.Product "Product"
// @Failure     404 {object} user.ErrorResponse "Product not found"
// @Failure     500 {object} user.ErrorResponse "Server error"
// @Router      /api/products/{id} [get]
func GetProduct(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}

	query := db.DBConn.
		Preload("Images").
		Preload("Attrs").
		Preload("Category")

	// цифровой параметр - ID, иначе - slug
	var product models.Product
	if productID, parseErr := strconv.ParseUint(c.Params("id"), 10, 64); parseErr == nil && productID > 0 {
		err := query.First(&product, productID).Error
		switch {
		case err == gorm.ErrRecordNotFound:
			return fiber.NewError(fiber.StatusNotFound, "product not found")
		case err != nil:
			return fiber.NewError(fiber.StatusInternalServerError, "failed to get product")
		}
	} else {
		err := query.Where("slug = ?", c.Params("id")).First(&product).Error
		switch {
		case err == gorm.ErrRecordNotFound:
			return fiber.NewError(fiber.StatusNotFound, "product not found")
		case err != nil:
			return fiber.NewError(fiber.StatusInternalServerError, "failed to get product")
		}
	}

	return c.JSON(product)
}
