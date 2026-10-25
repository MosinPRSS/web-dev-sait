package user

import (
	"errors"

	"web_dev/db"
	"web_dev/middleware"
	"web_dev/models"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// favoriteInput - тело запроса добавления в избранное
type favoriteInput struct {
	ProductID uint `json:"product_id" example:"9"`
}

func currentFavorites(userID uint) ([]models.Favorite, error) {
	var favorites []models.Favorite
	err := db.DBConn.
		Preload("Product").
		Preload("Product.Images").
		Where("user_id = ?", userID).
		Order("id").
		Find(&favorites).
		Error
	return favorites, err
}

// ListFavorites - GET /api/user/me/favorites
//
// @Summary     Избранные товары
// @Description Список избранных товаров текущего пользователя.
// @Tags        favorites
// @Security    BearerAuth
// @Produce     json
// @Success     200 {array} models.Favorite "Список избранного"
// @Failure     401 {object} ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     500 {object} ErrorResponse "Серверная ошибка"
// @Router      /api/user/me/favorites [get]
func ListFavorites(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}
	favorites, err := currentFavorites(middleware.AuthUserID(c))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get favorites")
	}
	return c.JSON(favorites)
}

// PostFavorite - POST /api/user/me/favorites
//
// @Summary     Добавить товар в избранное
// @Description Добавляет товар текущего пользователя в избранное.
// @Description Повторное добавление не создаёт дубликат (идемпотентно).
// @Tags        favorites
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       input body favoriteInput true "ID товара"
// @Success     201 {object} models.Favorite "Товар добавлен в избранное"
// @Failure     200 {object} models.Favorite "Товар уже в избранном"
// @Failure     400 {object} ErrorResponse "Неверные данные"
// @Failure     401 {object} ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     404 {object} ErrorResponse "Товар не найден"
// @Failure     500 {object} ErrorResponse "Серверная ошибка"
// @Router      /api/user/me/favorites [post]
func PostFavorite(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}

	var in favoriteInput
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	if in.ProductID == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "product_id is required")
	}

	var product models.Product
	err := db.DBConn.First(&product, in.ProductID).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return fiber.NewError(fiber.StatusNotFound, "product not found")
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get product")
	}

	userID := middleware.AuthUserID(c)
	var favorite models.Favorite
	err = db.DBConn.Where("user_id = ? AND product_id = ?", userID, product.ID).First(&favorite).Error
	switch {
	case err == nil:
		// уже в избранном - идемпотентный ответ
		return c.JSON(&favorite)
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get favorite")
	}

	favorite = models.Favorite{UserID: userID, ProductID: product.ID}
	if err := db.DBConn.Create(&favorite).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to add favorite")
	}

	db.DBConn.Preload("Product").Preload("Product.Images").First(&favorite, favorite.ID)
	return c.Status(fiber.StatusCreated).JSON(&favorite)
}

// DeleteFavorite - DELETE /api/user/me/favorites/:productId
//
// @Summary     Удалить товар из избранного
// @Description Убирает товар из избранного текущего пользователя.
// @Tags        favorites
// @Security    BearerAuth
// @Produce     json
// @Param       productId path integer true "ID товара"
// @Success     200 {object} fiber.Map "Товар удалён из избранного"
// @Failure     401 {object} ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     404 {object} ErrorResponse "Товар не найден в избранном"
// @Failure     500 {object} ErrorResponse "Серверная ошибка"
// @Router      /api/user/me/favorites/{productId} [delete]
func DeleteFavorite(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}

	// параметр пути - product_id, а не primary key записи
	result := db.DBConn.
		Where("user_id = ? AND product_id = ?", middleware.AuthUserID(c), c.Params("productId")).
		Delete(&models.Favorite{})
	if result.Error != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to delete favorite")
	}
	if result.RowsAffected == 0 {
		return fiber.NewError(fiber.StatusNotFound, "favorites item not found")
	}

	return c.JSON(fiber.Map{
		"status": "favorites item removed",
	})
}
