package router

import (
	"errors"
	"log"

	"web_dev/modules/media"
	"web_dev/modules/product"
	"web_dev/modules/swagger"
	"web_dev/modules/user"

	"github.com/gofiber/fiber/v3"
)

// ErrorHandler - отдаёт ошибки в JSON: {"error": "..."}.
// Статус берётся из fiber.NewError, по умолчанию 500.
func ErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := err.Error()
	var fe *fiber.Error
	if errors.As(err, &fe) {
		code = fe.Code
		message = fe.Message
	}
	return c.Status(code).JSON(fiber.Map{
		"error": message,
	})
}

func Router(a *fiber.App) {
	// CORS: клиент на другом порту (vite :5173) ходит в API напрямую
	a.Use(func(c fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", "*")
		if c.Method() == fiber.MethodOptions {
			c.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			return c.SendStatus(fiber.StatusNoContent)
		}
		return c.Next()
	})

	a.Use(func(c fiber.Ctx) error {
		log.Printf("%d %s - %s",
			c.Response().StatusCode(),
			c.Request().Header.Method(),
			c.Request().URI(),
		)
		return c.Next()
	})

	// media: files uploaded to the server (avatars, product photos)
	media.Routes(a)

	// user routes
	user.Routes(a)

	// public catalog routes
	product.Routes(a)

	// OpenAPI docs routes
	swagger.Routes(a)

	a.Get("/health", Health)
}

// Health - GET /health
//
// @Summary     Проверка живости сервиса
// @Description Возвращает статус сервера. Используется healthcheck'ами.
// @Tags        service
// @Produce     json
// @Success     200 {object} fiber.Map "Сервис работает"
// @Router      /health [get]
func Health(c fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "ok",
		"app":    "MATERIAL_EXPRESS",
	})
}
