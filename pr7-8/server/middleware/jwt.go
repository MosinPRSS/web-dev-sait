package middleware

import (
	"slices"
	"strings"

	"web_dev/utils"

	"github.com/gofiber/fiber/v3"
)

const (
	// LocalsUserID - ключ в c.Locals, в котором хранится ID авторизованного пользователя
	LocalsUserID = "auth_user_id"
	// LocalsRole - ключ в c.Locals, в котором хранится роль авторизованного пользователя
	LocalsRole = "auth_role"
)

// Protected - middleware авторизации по JWT.
// Ожидает заголовок Authorization: Bearer <token>,
// при успехе кладёт userID и роль в Locals и передаёт управление дальше.
func Protected() fiber.Handler {
	return func(c fiber.Ctx) error {
		auth := c.Get("Authorization")
		if auth == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "missing Authorization header")
		}
		token, ok := strings.CutPrefix(auth, "Bearer ")
		if !ok || token == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "expected Authorization header of 'Bearer <token>' format")
		}

		claims, err := utils.ParseToken(token)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid or expired token")
		}

		c.Locals(LocalsUserID, claims.UserID)
		c.Locals(LocalsRole, claims.Role)
		return c.Next()
	}
}

// RequireRole - дополнительная проверка роли (используется после Protected)
func RequireRole(roles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		role := AuthRole(c)
		if !slices.Contains(roles, role) {
			return fiber.NewError(fiber.StatusForbidden, "insufficient permissions")
		}
		return c.Next()
	}
}

// AuthUserID - ID авторизованного пользователя из Locals (0 если нет)
func AuthUserID(c fiber.Ctx) uint {
	if id, ok := c.Locals(LocalsUserID).(uint); ok {
		return id
	}
	return 0
}

// AuthRole - роль авторизованного пользователя из Locals ("" если нет)
func AuthRole(c fiber.Ctx) string {
	if role, ok := c.Locals(LocalsRole).(string); ok {
		return role
	}
	return ""
}
