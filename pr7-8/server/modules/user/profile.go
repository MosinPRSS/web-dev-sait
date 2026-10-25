package user

import (
	"strings"
	"unicode/utf8"

	"web_dev/db"
	"web_dev/middleware"
	"web_dev/models"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// currentUser - загружает пользователя из БД по ID из JWT (Locals)
func currentUser(c fiber.Ctx) (*models.User, error) {
	var user models.User
	err := db.DBConn.
		Preload("Cart").
		Preload("Avatar").
		First(&user, middleware.AuthUserID(c)).
		Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Me - GET /api/user/me
//
// @Summary     Профиль текущего пользователя
// @Description Возвращает данные авторизованного пользователя (по JWT) с корзиной и аватаром.
// @Tags        user
// @Security    BearerAuth
// @Produce     json
// @Success     200 {object} models.User "Профиль пользователя"
// @Failure     401 {object} ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     500 {object} ErrorResponse "Серверная ошибка"
// @Router      /api/user/me [get]
func Me(c fiber.Ctx) error {
	user, err := currentUser(c)
	switch {
	case err == gorm.ErrRecordNotFound:
		return fiber.NewError(fiber.StatusUnauthorized, "user from token not found")
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get user")
	}
	return c.JSON(user)
}

// updateProfileInput - тело запроса обновления профиля
type updateProfileInput struct {
	Name string `json:"name" example:"Иван Иванов"`
}

// UpdateProfile - PUT /api/user/me
//
// @Summary     Обновление профиля
// @Description Обновляет имя текущего пользователя (email менять нельзя, сам JWT остаётся валидным).
// @Tags        user
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       input body updateProfileInput true "Новое имя"
// @Success     200 {object} models.User "Обновлённый профиль"
// @Failure     400 {object} ErrorResponse "Ошибка валидации имени"
// @Failure     401 {object} ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     500 {object} ErrorResponse "Серверная ошибка"
// @Router      /api/user/me [put]
func UpdateProfile(c fiber.Ctx) error {
	var in updateProfileInput
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case utf8.RuneCountInString(in.Name) < 2:
		return fiber.NewError(fiber.StatusBadRequest, "name must be at least 2 characters long")
	case utf8.RuneCountInString(in.Name) > 100:
		return fiber.NewError(fiber.StatusBadRequest, "name must be at most 100 characters long")
	}

	user, err := currentUser(c)
	switch {
	case err == gorm.ErrRecordNotFound:
		return fiber.NewError(fiber.StatusUnauthorized, "user from token not found")
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get user")
	}

	user.Name = in.Name
	if err := db.DBConn.Save(user).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to update user")
	}
	return c.JSON(user)
}

// DeleteAccount - DELETE /api/user/me
//
// @Summary     Удаление аккаунта
// @Description Помечает аккаунт как удалённый (soft-delete).
// @Description После этого вход по паролю и доступ к данным недоступны;
// @Description выданные JWT остаются подписанными, но данные пользователя недоступны.
// @Tags        user
// @Security    BearerAuth
// @Produce     json
// @Success     200 {object} fiber.Map "Аккаунт удалён"
// @Failure     401 {object} ErrorResponse "JWT отсутствует, невалиден, истёк или пользователь недоступен"
// @Failure     500 {object} ErrorResponse "Серверная ошибка"
// @Router      /api/user/me [delete]
func DeleteAccount(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}

	var user models.User
	err := db.DBConn.First(&user, middleware.AuthUserID(c)).Error
	switch {
	case err == gorm.ErrRecordNotFound:
		return fiber.NewError(fiber.StatusUnauthorized, "user from token not found")
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get user")
	}

	if err := db.DBConn.Delete(&user).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to delete account")
	}
	return c.JSON(fiber.Map{
		"status": "account deleted",
	})
}
