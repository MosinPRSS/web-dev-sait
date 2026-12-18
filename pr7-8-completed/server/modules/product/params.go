package product

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)

// paramID - у path-параметра должен быть валидный числовой ID
func paramID(c fiber.Ctx, key string) (uint, error) {
	value, err := strconv.ParseUint(c.Params(key), 10, 64)
	if err != nil || value == 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "invalid "+key+" parameter")
	}
	return uint(value), nil
}
