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

// createCategoryInput - тело запроса создания категории
type createCategoryInput struct {
	Name        string `json:"name" example:"Краски и лаки"`
	Slug        string `json:"slug" example:"kraski-i-laki"`
	Description string `json:"description" example:"Краски, лаки и грунтовки"`
}

// updateCategoryInput - частичное обновление категории
type updateCategoryInput struct {
	Name        *string `json:"name"`
	Slug        *string `json:"slug"`
	Description *string `json:"description"`
}

// CreateCategory - POST /api/categories (admin)
//
// @Summary     Создать категорию
// @Description Создаёт категорию товаров. Доступно только роли admin.
// @Description Slug генерируется из name, если не указан.
// @Tags        categories
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       input body createCategoryInput true "Данные категории"
// @Success     201 {object} models.Category "Категория создана"
// @Failure     400 {object} user.ErrorResponse "Ошибка валидации данных"
// @Failure     401 {object} user.ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     403 {object} user.ErrorResponse "Недостаточно прав (нужна роль admin)"
// @Failure     409 {object} user.ErrorResponse "Имя или slug уже заняты"
// @Failure     500 {object} user.ErrorResponse "Серверная ошибка"
// @Router      /api/categories [post]
func CreateCategory(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}
	if role := middleware.AuthRole(c); role != "admin" {
		return fiber.NewError(fiber.StatusForbidden, "requires admin role")
	}

	var in createCategoryInput
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	in.Name = strings.TrimSpace(in.Name)
	if len(in.Name) < 3 {
		return fiber.NewError(fiber.StatusBadRequest, "name must be at least 3 characters long")
	}

	slug := strings.TrimSpace(in.Slug)
	if slug == "" {
		slug = utils.Slugify(in.Name)
	}
	if slug == "" {
		return fiber.NewError(fiber.StatusBadRequest, "slug must be provided (name is not slug-friendly)")
	}

	var count int64
	db.DBConn.Model(&models.Category{}).Where("slug = ? OR name = ?", slug, in.Name).Count(&count)
	if count > 0 {
		return fiber.NewError(fiber.StatusConflict, "category with this name or slug already exists")
	}

	category := models.Category{Name: in.Name, Slug: slug, Description: strings.TrimSpace(in.Description)}
	if err := db.DBConn.Create(&category).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to create category")
	}
	return c.Status(fiber.StatusCreated).JSON(category)
}

// UpdateCategory - PUT /api/categories/:id (admin)
//
// @Summary     Обновить категорию
// @Description Частичное обновление категории. Доступно только роли admin.
// @Tags        categories
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       id path integer true "ID категории"
// @Param       input body updateCategoryInput true "Поля для обновления"
// @Success     200 {object} models.Category "Обновлённая категория"
// @Failure     400 {object} user.ErrorResponse "Ошибка валидации данных"
// @Failure     401 {object} user.ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     403 {object} user.ErrorResponse "Недостаточно прав (нужна роль admin)"
// @Failure     404 {object} user.ErrorResponse "Категория не найдена"
// @Failure     409 {object} user.ErrorResponse "Slug уже занят"
// @Failure     500 {object} user.ErrorResponse "Серверная ошибка"
// @Router      /api/categories/{id} [put]
func UpdateCategory(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}
	if role := middleware.AuthRole(c); role != "admin" {
		return fiber.NewError(fiber.StatusForbidden, "requires admin role")
	}

	categoryID, err := paramID(c, "id")
	if err != nil {
		return err
	}
	var category models.Category
	err = db.DBConn.First(&category, categoryID).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return fiber.NewError(fiber.StatusNotFound, "category not found")
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get category")
	}

	var in updateCategoryInput
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}

	updates := map[string]any{}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if len(name) < 3 {
			return fiber.NewError(fiber.StatusBadRequest, "name must be at least 3 characters long")
		}
		updates["name"] = name
	}
	if in.Slug != nil {
		slug := strings.TrimSpace(*in.Slug)
		if slug != "" {
			var count int64
			db.DBConn.Model(&models.Category{}).Where("slug = ? AND id <> ?", slug, category.ID).Count(&count)
			if count > 0 {
				return fiber.NewError(fiber.StatusConflict, "category with this slug already exists")
			}
			updates["slug"] = slug
		}
	}
	if in.Description != nil {
		updates["description"] = *in.Description
	}

	if len(updates) > 0 {
		if err := db.DBConn.Model(&category).Updates(updates).Error; err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to update category")
		}
	}
	return c.JSON(category)
}

// DeleteCategory - DELETE /api/categories/:id (admin)
//
// @Summary     Удалить категорию
// @Description Удаляет категорию (soft-delete). Категорию с товарами удалить нельзя.
// @Description Доступно только роли admin.
// @Tags        categories
// @Security    BearerAuth
// @Produce     json
// @Param       id path integer true "ID категории"
// @Success     200 {object} fiber.Map "Категория удалена"
// @Failure     400 {object} user.ErrorResponse "Неверный ID"
// @Failure     401 {object} user.ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     403 {object} user.ErrorResponse "Недостаточно прав (нужна роль admin)"
// @Failure     404 {object} user.ErrorResponse "Категория не найдена"
// @Failure     409 {object} user.ErrorResponse "В категории есть товары"
// @Failure     500 {object} user.ErrorResponse "Серверная ошибка"
// @Router      /api/categories/{id} [delete]
func DeleteCategory(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}
	if role := middleware.AuthRole(c); role != "admin" {
		return fiber.NewError(fiber.StatusForbidden, "requires admin role")
	}

	categoryID, err := paramID(c, "id")
	if err != nil {
		return err
	}
	var category models.Category
	err = db.DBConn.First(&category, categoryID).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return fiber.NewError(fiber.StatusNotFound, "category not found")
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get category")
	}

	var productsCount int64
	db.DBConn.Model(&models.Product{}).Where("category_id = ?", category.ID).Count(&productsCount)
	if productsCount > 0 {
		return fiber.NewError(fiber.StatusConflict, "category contains products - remove products first")
	}

	if err := db.DBConn.Delete(&category).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to delete category")
	}
	return c.JSON(fiber.Map{
		"status": "category deleted",
	})
}
