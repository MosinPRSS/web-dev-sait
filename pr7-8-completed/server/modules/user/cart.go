package user

import (
	"errors"

	"web_dev/db"
	"web_dev/middleware"
	"web_dev/models"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// cartItemInput - тело запроса добавления/изменения позиции корзины
type cartItemInput struct {
	ProductID uint `json:"product_id" example:"9"`
	Quantity  uint `json:"quantity" example:"2"`
}

// currentUserCart - корзина текущего пользователя (создаёт, если не создана)
func currentUserCart(userID uint) (*models.Cart, error) {
	var cart models.Cart
	err := db.DBConn.Where("user_id = ?", userID).First(&cart).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		cart = models.Cart{UserID: userID}
		if err := db.DBConn.Create(&cart).Error; err != nil {
			return nil, err
		}
		return &cart, nil
	case err != nil:
		return nil, err
	}
	return &cart, nil
}

// cartWithItems - корзина с позициями, товарами и их фото
func cartWithItems(cartID uint) (*models.Cart, error) {
	var cart models.Cart
	err := db.DBConn.
		Preload("Items").
		Preload("Items.Product").
		Preload("Items.Product.Images").
		First(&cart, cartID).
		Error
	if err != nil {
		return nil, err
	}
	return &cart, nil
}

// GetCart - GET /api/user/me/cart
//
// @Summary     Корзина текущего пользователя
// @Description Возвращает корзину с позициями, товарами и их изображениями.
// @Tags        cart
// @Security    BearerAuth
// @Produce     json
// @Success     200 {object} models.Cart "Корзина с позициями"
// @Failure     401 {object} ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     404 {object} ErrorResponse "Корзина не найдена"
// @Failure     500 {object} ErrorResponse "Серверная ошибка"
// @Router      /api/user/me/cart [get]
func GetCart(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}
	cart, err := cartWithItems(middleware.AuthUserID(c))
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return fiber.NewError(fiber.StatusNotFound, "cart not found")
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get cart")
	}
	return c.JSON(cart)
}

// PostCartItem - POST /api/user/me/cart/items
//
// @Summary     Добавить товар в корзину
// @Description Добавляет товар с количеством. Правило магазина: одинаковые товары
// @Description в корзине суммируются (пила + пила = 2 пилы в одной позиции).
// @Description Учитывается остаток на складе; products без availability отклоняются.
// @Tags        cart
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       input body cartItemInput true "Товар и количество"
// @Success     201 {object} models.Cart "Обновлённая корзина"
// @Failure     400 {object} ErrorResponse "Неверные данные или не хватает остатка"
// @Failure     401 {object} ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     404 {object} ErrorResponse "Товар не найден"
// @Failure     500 {object} ErrorResponse "Серверная ошибка"
// @Router      /api/user/me/cart/items [post]
func PostCartItem(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}

	var in cartItemInput
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	if in.ProductID == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "product_id is required")
	}
	if in.Quantity == 0 {
		in.Quantity = 1
	}

	var product models.Product
	err := db.DBConn.First(&product, in.ProductID).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return fiber.NewError(fiber.StatusNotFound, "product not found")
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get product")
	}
	if !product.InStock {
		return fiber.NewError(fiber.StatusBadRequest, "product is out of stock")
	}

	cart, err := currentUserCart(middleware.AuthUserID(c))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get cart")
	}

	// одинаковые товары суммируются в одной позиции (бизнес-правило из техзадания)
	var item models.CartItem
	err = db.DBConn.Where("cart_id = ? AND product_id = ?", cart.ID, product.ID).First(&item).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		if in.Quantity > uint(product.Stock) {
			return fiber.NewError(fiber.StatusBadRequest, "not enough stock")
		}
		item = models.CartItem{CartID: cart.ID, ProductID: product.ID, Quantity: in.Quantity}
		if err := db.DBConn.Create(&item).Error; err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to add item to cart")
		}
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get cart item")
	default:
		if item.Quantity+in.Quantity > uint(product.Stock) {
			return fiber.NewError(fiber.StatusBadRequest, "not enough stock")
		}
		item.Quantity += in.Quantity
		if err := db.DBConn.Save(&item).Error; err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to update cart item")
		}
	}

	updated, err := cartWithItems(cart.ID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get cart")
	}
	return c.Status(fiber.StatusCreated).JSON(updated)
}

// PutCartItem - PUT /api/user/me/cart/items/:itemId
//
// @Summary     Изменить количество позиции
// @Description Устанавливает новое количество позиции корзины.
// @Description Позиция должна принадлежать корзине текущего пользователя.
// @Tags        cart
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       itemId path integer true "ID позиции корзины"
// @Param       input body cartItemInput true "Новое количество"
// @Success     200 {object} models.Cart "Обновлённая корзина"
// @Failure     400 {object} ErrorResponse "Неверные данные или не хватает остатка"
// @Failure     401 {object} ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     404 {object} ErrorResponse "Позиция не найдена"
// @Failure     500 {object} ErrorResponse "Серверная ошибка"
// @Router      /api/user/me/cart/items/{itemId} [put]
func PutCartItem(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}

	var in cartItemInput
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	if in.Quantity == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "quantity must be at least 1")
	}

	cart, err := currentUserCart(middleware.AuthUserID(c))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get cart")
	}

	// проверяем принадлежность позиции корзине текущего пользователя
	var item models.CartItem
	err = db.DBConn.Where("cart_id = ?", cart.ID).First(&item, c.Params("itemId")).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return fiber.NewError(fiber.StatusNotFound, "cart item not found")
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get cart item")
	}

	var product models.Product
	if err := db.DBConn.First(&product, item.ProductID).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get product")
	}
	if !product.InStock {
		return fiber.NewError(fiber.StatusBadRequest, "product is out of stock")
	}
	if in.Quantity > uint(product.Stock) {
		return fiber.NewError(fiber.StatusBadRequest, "not enough stock")
	}

	item.Quantity = in.Quantity
	if err := db.DBConn.Save(&item).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to update cart item")
	}

	updated, err := cartWithItems(cart.ID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get cart")
	}
	return c.JSON(updated)
}

// DeleteCartItem - DELETE /api/user/me/cart/items/:itemId
//
// @Summary     Удалить позицию корзины
// @Description Удаляет позицию корзины текущего пользователя.
// @Tags        cart
// @Security    BearerAuth
// @Produce     json
// @Param       itemId path integer true "ID позиции корзины"
// @Success     200 {object} models.Cart "Обновлённая корзина"
// @Failure     401 {object} ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     404 {object} ErrorResponse "Позиция не найдена"
// @Failure     500 {object} ErrorResponse "Серверная ошибка"
// @Router      /api/user/me/cart/items/{itemId} [delete]
func DeleteCartItem(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}

	cart, err := currentUserCart(middleware.AuthUserID(c))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get cart")
	}

	// позиция должна принадлежать корзине текущего пользователя
	result := db.DBConn.Where("cart_id = ?", cart.ID).Delete(&models.CartItem{}, c.Params("itemId"))
	if result.Error != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to delete cart item")
	}
	if result.RowsAffected == 0 {
		return fiber.NewError(fiber.StatusNotFound, "cart item not found")
	}

	updated, err := cartWithItems(cart.ID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get cart")
	}
	return c.JSON(updated)
}

// ClearCart - DELETE /api/user/me/cart
//
// @Summary     Очистить корзину
// @Description Удаляет все позиции из корзины пользователя.
// @Tags        cart
// @Security    BearerAuth
// @Produce     json
// @Success     200 {object} models.Cart "Пустая корзина"
// @Failure     401 {object} ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     500 {object} ErrorResponse "Серверная ошибка"
// @Router      /api/user/me/cart [delete]
func ClearCart(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}

	cart, err := currentUserCart(middleware.AuthUserID(c))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get cart")
	}
	if err := db.DBConn.Where("cart_id = ?", cart.ID).Delete(&models.CartItem{}).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to clear cart")
	}

	updated, err := cartWithItems(cart.ID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get cart")
	}
	return c.JSON(updated)
}
