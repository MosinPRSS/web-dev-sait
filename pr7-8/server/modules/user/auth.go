package user

import (
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"

	"web_dev/db"
	"web_dev/models"
	"web_dev/utils"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// registerInput - тело запроса регистрации
type registerInput struct {
	Name     string `json:"name" example:"Иван Иванов"`
	Email    string `json:"email" example:"ivan@example.ru"`
	Password string `json:"password" example:"secret123"`
}

// loginInput - тело запроса входа
type loginInput struct {
	Email    string `json:"email" example:"admin@material-express.ru"`
	Password string `json:"password" example:"admin123"`
}

// authResponse - ответ на успешную регистрацию/вход
type authResponse struct {
	Token string       `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	User  *models.User `json:"user"`
}

func (in *registerInput) validate() error {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))

	_, emailErr := mail.ParseAddress(in.Email)
	switch {
	case utf8.RuneCountInString(in.Name) < 2:
		return errors.New("name must be at least 2 characters long")
	case utf8.RuneCountInString(in.Name) > 100:
		return errors.New("name must be at most 100 characters long")
	case emailErr != nil:
		return errors.New("invalid email")
	case utf8.RuneCountInString(in.Password) < 6:
		return errors.New("password must be at least 6 characters long")
	case utf8.RuneCountInString(in.Password) > 72: // лимит bcrypt
		return errors.New("password must be at most 72 characters long")
	}
	return nil
}

// userExists - проверяет email
func userExists(email string) (bool, error) {
	var count int64
	err := db.DBConn.Model(&models.User{}).Where("email = ?", email).Count(&count).Error
	return count > 0, err
}

// issueToken - генерирует JWT для пользователя
func issueToken(user *models.User) (string, error) {
	return utils.GenerateToken(user.ID, user.Role, user.Email)
}

// Register - POST /api/user/register
//
// @Summary     Регистрация пользователя
// @Description Создаёт пользователя с ролью buyer и личной корзиной, возвращает JWT и данные пользователя.
// @Description Требования: имя 2-100 символов, валидный email, пароль 6-72 символа.
// @Tags        auth
// @Accept      json
// @Produce     json
// @Param       input body registerInput true "Данные для регистрации"
// @Success     201 {object} authResponse "Пользователь создан"
// @Failure     400 {object} ErrorResponse "Ошибка валидации данных"
// @Failure     409 {object} ErrorResponse "Email уже занят"
// @Failure     500 {object} ErrorResponse "Серверная ошибка"
// @Router      /api/user/register [post]
func Register(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}

	var in registerInput
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := in.validate(); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if exists, err := userExists(in.Email); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to check email uniqueness")
	} else if exists {
		return fiber.NewError(fiber.StatusConflict, "user with this email already exists")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to hash password")
	}

	user := models.User{
		Name:     in.Name,
		Email:    in.Email,
		Password: string(hashed),
		Role:     "buyer",
		Cart:     &models.Cart{},
	}
	if err := db.DBConn.Create(&user).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to create user")
	}

	token, err := issueToken(&user)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to generate token")
	}

	return c.Status(fiber.StatusCreated).JSON(authResponse{Token: token, User: &user})
}

// Login - POST /api/user/login
//
// @Summary     Вход (аутентификация)
// @Description Проверяет email и пароль, возвращает JWT и данные пользователя.
// @Description Ответы на "нет такого email" и "неверный пароль" идентичны (401).
// @Tags        auth
// @Accept      json
// @Produce     json
// @Param       input body loginInput true "Данные для входа"
// @Success     200 {object} authResponse "JWT выдан"
// @Failure     400 {object} ErrorResponse "Не переданы email или пароль"
// @Failure     401 {object} ErrorResponse "Неверный email или пароль"
// @Failure     500 {object} ErrorResponse "Серверная ошибка"
// @Router      /api/user/login [post]
func Login(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}

	var in loginInput
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))
	if in.Email == "" || in.Password == "" {
		return fiber.NewError(fiber.StatusBadRequest, "email and password are required")
	}

	var user models.User
	err := db.DBConn.Where("email = ?", in.Email).First(&user).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return fiber.NewError(fiber.StatusUnauthorized, "incorrect email or password")
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get user")
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(in.Password)) != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "incorrect email or password")
	}

	token, err := issueToken(&user)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to generate token")
	}

	return c.JSON(authResponse{Token: token, User: &user})
}
