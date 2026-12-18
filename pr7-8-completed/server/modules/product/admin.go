package product

import (
	"errors"
	"strings"

	"web_dev/db"
	"web_dev/middleware"
	"web_dev/models"
	"web_dev/utils"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// attrInput - характеристика при создании/обновлении товара
type attrInput struct {
	Name  string `json:"name" example:"Мощность"`
	Value string `json:"value" example:"2100 Вт"`
}

// createProductInput - тело запроса создания товара
type createProductInput struct {
	Name        string      `json:"name" example:"Пила циркулярная Stavr ПДЭ-195/1200"`
	Slug        string      `json:"slug" example:"pila-stavr-pde-195-1200"`
	Description string      `json:"description" example:"Сетевая дисковая пила"`
	Price       float64     `json:"price" example:"4599.5"`
	Unit        string      `json:"unit" example:"шт."`
	Brand       string      `json:"brand" example:"Stavr"`
	Stock       int         `json:"stock" example:"10"`
	CategoryID  uint        `json:"category_id" example:"3"`
	Attrs       []attrInput `json:"attrs"`
}

// updateProductInput - тело запроса обновления товара.
// Поля-эдр: отсутствующие поля не меняются (частичное обновление)
type updateProductInput struct {
	Name        *string      `json:"name"`
	Slug        *string      `json:"slug"`
	Description *string      `json:"description"`
	Price       *float64     `json:"price"`
	Unit        *string      `json:"unit"`
	Brand       *string      `json:"brand"`
	Stock       *int         `json:"stock"`
	CategoryID  *uint        `json:"category_id"`
	Attrs       *[]attrInput `json:"attrs"`
}

// validateProductInput - проверки, общие для создания/обновления товара
func validateProductInput(in createProductInput) string {
	switch {
	case len(strings.TrimSpace(in.Name)) < 3:
		return "name must be at least 3 characters long"
	case in.Price < 0:
		return "price must be not negative"
	case in.Stock < 0:
		return "stock must be not negative"
	}
	return ""
}

// productFull - загрузить товар с изображениями и характеристиками
func productFull(id uint) (*models.Product, error) {
	var product models.Product
	err := db.DBConn.
		Preload("Images").
		Preload("Attrs").
		Preload("Category").
		First(&product, id).
		Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// CreateProduct - POST /api/products (admin, seller)
//
// @Summary     Создать товар
// @Description Создаёт товар с характеристиками. Доступно ролям admin и seller.
// @Description Автоматический бортовой slug генерируется из name, если slug не указан.
// @Tags        products
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       input body createProductInput true "Данные товара"
// @Success     201 {object} models.Product "Товар создан"
// @Failure     400 {object} user.ErrorResponse "Ошибка валидации данных"
// @Failure     401 {object} user.ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     403 {object} user.ErrorResponse "Недостаточно прав (нужны admin или seller)"
// @Failure     404 {object} user.ErrorResponse "Категория не найдена"
// @Failure     409 {object} user.ErrorResponse "Slug уже занят"
// @Failure     500 {object} user.ErrorResponse "Серверная ошибка"
// @Router      /api/products [post]
func CreateProduct(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}
	if role := middleware.AuthRole(c); role != "admin" && role != "seller" {
		return fiber.NewError(fiber.StatusForbidden, "requires admin or seller role")
	}

	var in createProductInput
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	if problem := validateProductInput(in); problem != "" {
		return fiber.NewError(fiber.StatusBadRequest, problem)
	}

	var category models.Category
	err := db.DBConn.First(&category, in.CategoryID).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return fiber.NewError(fiber.StatusNotFound, "category not found")
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get category")
	}

	slug := strings.TrimSpace(in.Slug)
	if slug == "" {
		slug = utils.Slugify(in.Name)
	}
	if slug == "" {
		return fiber.NewError(fiber.StatusBadRequest, "slug must be provided (name is not slug-friendly)")
	}

	var count int64
	db.DBConn.Model(&models.Product{}).Where("slug = ?", slug).Count(&count)
	if count > 0 {
		return fiber.NewError(fiber.StatusConflict, "product with this slug already exists")
	}

	unit := strings.TrimSpace(in.Unit)
	if unit == "" {
		unit = "шт."
	}

	attrs := make([]models.Attr, 0, len(in.Attrs))
	for _, a := range in.Attrs {
		attrs = append(attrs, models.Attr{Name: strings.TrimSpace(a.Name), Value: strings.TrimSpace(a.Value)})
	}

	var catID = in.CategoryID
	product := models.Product{
		Name:        strings.TrimSpace(in.Name),
		Slug:        slug,
		Description: in.Description,
		Price:       in.Price,
		Unit:        unit,
		Brand:       strings.TrimSpace(in.Brand),
		InStock:     in.Stock > 0,
		Stock:       in.Stock,
		CategoryID:  &catID,
		Attrs:       attrs,
	}
	if err := db.DBConn.Create(&product).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to create product")
	}

	created, err := productFull(product.ID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get product")
	}
	return c.Status(fiber.StatusCreated).JSON(created)
}

// UpdateProduct - PUT /api/products/:id (admin, seller)
//
// @Summary     Обновить товар
// @Description Частичное обновление товара: отсутствующие поля не меняются.
// @Description При обновлении attrs старые характеристики заменяются новыми.
// @Description Доступно ролям admin и seller.
// @Tags        products
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       id path integer true "ID товара"
// @Param       input body updateProductInput true "Поля для обновления"
// @Success     200 {object} models.Product "Обновлённый товар"
// @Failure     400 {object} user.ErrorResponse "Ошибка валидации данных"
// @Failure     401 {object} user.ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     403 {object} user.ErrorResponse "Недостаточно прав (нужны admin или seller)"
// @Failure     404 {object} user.ErrorResponse "Товар не найден"
// @Failure     500 {object} user.ErrorResponse "Серверная ошибка"
// @Router      /api/products/{id} [put]
func UpdateProduct(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}
	if role := middleware.AuthRole(c); role != "admin" && role != "seller" {
		return fiber.NewError(fiber.StatusForbidden, "requires admin or seller role")
	}

	productID, err := paramID(c, "id")
	if err != nil {
		return err
	}
	product, err := productFull(productID)
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return fiber.NewError(fiber.StatusNotFound, "product not found")
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get product")
	}

	var in updateProductInput
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}

	updates := map[string]any{}
	if in.Name != nil {
		if len(strings.TrimSpace(*in.Name)) < 3 {
			return fiber.NewError(fiber.StatusBadRequest, "name must be at least 3 characters long")
		}
		updates["name"] = strings.TrimSpace(*in.Name)
	}
	if in.Slug != nil {
		slug := strings.TrimSpace(*in.Slug)
		if slug != "" {
			var count int64
			db.DBConn.Model(&models.Product{}).Where("slug = ? AND id <> ?", slug, product.ID).Count(&count)
			if count > 0 {
				return fiber.NewError(fiber.StatusConflict, "product with this slug already exists")
			}
			updates["slug"] = slug
		}
	}
	if in.Description != nil {
		updates["description"] = *in.Description
	}
	if in.Price != nil {
		if *in.Price < 0 {
			return fiber.NewError(fiber.StatusBadRequest, "price must be not negative")
		}
		updates["price"] = *in.Price
	}
	if in.Unit != nil {
		unit := strings.TrimSpace(*in.Unit)
		if unit == "" {
			unit = "шт."
		}
		updates["unit"] = unit
	}
	if in.Brand != nil {
		updates["brand"] = strings.TrimSpace(*in.Brand)
	}
	if in.Stock != nil {
		if *in.Stock < 0 {
			return fiber.NewError(fiber.StatusBadRequest, "stock must be not negative")
		}
		updates["stock"] = *in.Stock
		updates["in_stock"] = *in.Stock > 0
	}
	if in.CategoryID != nil && *in.CategoryID != 0 {
		var category models.Category
		err := db.DBConn.First(&category, *in.CategoryID).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return fiber.NewError(fiber.StatusNotFound, "category not found")
		case err != nil:
			return fiber.NewError(fiber.StatusInternalServerError, "failed to get category")
		default:
			updates["category_id"] = *in.CategoryID
		}
	}
	if len(updates) > 0 {
		if err := db.DBConn.Model(product).Updates(updates).Error; err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to update product")
		}
	}

	if in.Attrs != nil {
		// характеристики заменяются целиком (как описано в эндпоинте)
		if err := db.DBConn.Where("product_id = ?", product.ID).Delete(&models.Attr{}).Error; err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to update product attrs")
		}
		attrs := make([]models.Attr, 0, len(*in.Attrs))
		for _, a := range *in.Attrs {
			attrs = append(attrs, models.Attr{ProductID: product.ID, Name: strings.TrimSpace(a.Name), Value: strings.TrimSpace(a.Value)})
		}
		if len(attrs) > 0 {
			if err := db.DBConn.Create(&attrs).Error; err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, "failed to update product attrs")
			}
		}
	}

	updated, err2 := productFull(product.ID)
	if err2 != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get product")
	}
	return c.JSON(updated)
}

// DeleteProduct - DELETE /api/products/:id (admin, seller)
//
// @Summary     Удалить товар
// @Description Удаляет товар (soft-delete), корзины пользователей остаются.
// @Description Доступно ролям admin и seller.
// @Tags        products
// @Security    BearerAuth
// @Produce     json
// @Param       id path integer true "ID товара"
// @Success     200 {object} fiber.Map "Товар удалён"
// @Failure     401 {object} user.ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     403 {object} user.ErrorResponse "Недостаточно прав (нужны admin или seller)"
// @Failure     404 {object} user.ErrorResponse "Товар не найден"
// @Failure     500 {object} user.ErrorResponse "Серверная ошибка"
// @Router      /api/products/{id} [delete]
func DeleteProduct(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}
	if role := middleware.AuthRole(c); role != "admin" && role != "seller" {
		return fiber.NewError(fiber.StatusForbidden, "requires admin or seller role")
	}

	productID, err := paramID(c, "id")
	if err != nil {
		return err
	}
	result := db.DBConn.Delete(&models.Product{}, productID)
	if result.Error != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to delete product")
	}
	if result.RowsAffected == 0 {
		return fiber.NewError(fiber.StatusNotFound, "product not found")
	}
	db.DBConn.Where("product_id = ?", productID).Delete(&models.Attr{})
	// избранное этого товара тоже больше не нужно
	db.DBConn.Where("product_id = ?", productID).Delete(&models.Favorite{})

	return c.JSON(fiber.Map{
		"status": "product deleted",
	})
}
