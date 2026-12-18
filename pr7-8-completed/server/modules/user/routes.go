package user

import (
	"web_dev/middleware"

	"github.com/gofiber/fiber/v3"
)

// Routes - регистрация пользовательских роутов:
//
//	публичные       — POST /api/user/register, POST /api/user/login
//	под JWT         — профиль, корзина, избранное, аватар
func Routes(a *fiber.App) {
	h := a.Group("/api/user")

	// публичные: аутентификация
	h.Post("/register", Register)
	h.Post("/login", Login)

	// защищённые: требуют заголовок Authorization: Bearer <token>
	protected := h.Group("", middleware.Protected())
	protected.Get("/me", Me)
	protected.Put("/me", UpdateProfile)
	protected.Delete("/me", DeleteAccount)

	// аватар
	protected.Post("/me/avatar", UploadAvatar)
	protected.Delete("/me/avatar", DeleteAvatar)

	// корзина
	protected.Get("/me/cart", GetCart)
	protected.Delete("/me/cart", ClearCart)
	protected.Post("/me/cart/items", PostCartItem)
	protected.Put("/me/cart/items/:itemId", PutCartItem)
	protected.Delete("/me/cart/items/:itemId", DeleteCartItem)

	// избранное
	protected.Get("/me/favorites", ListFavorites)
	protected.Post("/me/favorites", PostFavorite)
	protected.Delete("/me/favorites/:productId", DeleteFavorite)
}
