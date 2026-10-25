package product

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"web_dev/db"
	"web_dev/middleware"
	"web_dev/models"
	"web_dev/modules/media"
)

// maxProductImageSize - лимит размера фото товара
const maxProductImageSize = 5 * 1024 * 1024 // 5 MB

// UploadProductImage - POST /api/products/:id/images (admin, seller)
//
// @Summary     Загрузить фото товара
// @Description Принимает multipart/form-data с полем "file", сохраняет файл на сервер
// @Description (MEDIA_DIR/products) и добавляет в галерею товара.
// @Description Первое фото автоматически становится главным (is_primary).
// @Description Разрешены форматы: png, jpeg, gif; размер до 5 МБ.
// @Tags        products
// @Security    BearerAuth
// @Accept      multipart/form-data
// @Produce     json
// @Param       id path integer true "ID товара"
// @Param       file formData file true "Фото товара (png, jpeg, gif)"
// @Success     201 {object} models.ProductImage "Фото добавлено"
// @Failure     400 {object} user.ErrorResponse "Файл отсутствует, слишком большой или не изображение"
// @Failure     401 {object} user.ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     403 {object} user.ErrorResponse "Недостаточно прав (нужны admin или seller)"
// @Failure     404 {object} user.ErrorResponse "Товар не найден"
// @Failure     500 {object} user.ErrorResponse "Серверная ошибка"
// @Router      /api/products/{id}/images [post]
func UploadProductImage(c fiber.Ctx) error {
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
	var product models.Product
	err = db.DBConn.First(&product, productID).Error
	switch {
	case err == gorm.ErrRecordNotFound:
		return fiber.NewError(fiber.StatusNotFound, "product not found")
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get product")
	}

	file, err := c.FormFile("file")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "field 'file' with image is required")
	}
	if file.Size > maxProductImageSize {
		return fiber.NewError(fiber.StatusBadRequest, "image must be at most 5 MB")
	}

	// полностью читаем загруженный файл: он нужен и для проверки, и для сохранения
	fh, err := file.Open()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to read uploaded file")
	}
	defer fh.Close()
	raw := make([]byte, file.Size)
	if _, err := io.ReadFull(fh, raw); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to read uploaded file")
	}

	config, err := media.DecodeImage(raw)
	if err != nil {
		return err
	}

	// уникальное имя файла на диске
	filename := fmt.Sprintf("product_%d_%s.%s", productID, uuid.NewString()[:13], config.Format)
	dst := filepath.Join(media.Subdir(media.DirProducts), filename)
	if err := os.WriteFile(dst, raw, 0o644); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to store image file")
	}

	// первое фото товара автоматически становится главным
	var primaryCount int64
	db.DBConn.Model(&models.ProductImage{}).Where("product_id = ? AND is_primary = ?", product.ID, true).Count(&primaryCount)

	image := models.ProductImage{
		Image: models.Image{
			Filename: filename,
			Filepath: "/media/" + media.DirProducts + "/" + filename,
			Width:    config.Width,
			Height:   config.Height,
		},
		ProductID: product.ID,
		IsPrimary: primaryCount == 0,
	}
	if err := db.DBConn.Create(&image).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to save image")
	}
	return c.Status(fiber.StatusCreated).JSON(image)
}

// DeleteProductImage - DELETE /api/products/:id/images/:imageId (admin, seller)
//
// @Summary     Удалить фото товара
// @Description Удаляет запись фото из галереи и файл с сервера.
// @Description Файл удаляется только если он не используется другими товарами.
// @Tags        products
// @Security    BearerAuth
// @Produce     json
// @Param       id path integer true "ID товара"
// @Param       imageId path integer true "ID записи фото"
// @Success     200 {object} fiber.Map "Фото удалено"
// @Failure     401 {object} user.ErrorResponse "JWT отсутствует, невалиден или истёк"
// @Failure     403 {object} user.ErrorResponse "Недостаточно прав (нужны admin или seller)"
// @Failure     404 {object} user.ErrorResponse "Фото не найдено"
// @Failure     500 {object} user.ErrorResponse "Серверная ошибка"
// @Router      /api/products/{id}/images/{imageId} [delete]
func DeleteProductImage(c fiber.Ctx) error {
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
	imageID, err := paramID(c, "imageId")
	if err != nil {
		return err
	}

	var image models.ProductImage
	err = db.DBConn.Where("product_id = ?", productID).First(&image, imageID).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return fiber.NewError(fiber.StatusNotFound, "product image not found")
	case err != nil:
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get product image")
	}

	if err := db.DBConn.Delete(&image).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to delete product image")
	}

	// файл удаляется с диска только если он больше нигде не используется
	// (обычный Count не учитывает soft-delete записи - их файлы считаются свободными)
	var usedCount int64
	db.DBConn.Model(&models.ProductImage{}).Where("filename = ?", image.Filename).Count(&usedCount)
	if usedCount == 0 {
		local := filepath.Join(media.MediaDir(), media.DirProducts, image.Filename)
		_ = os.Remove(local)
	}

	return c.JSON(fiber.Map{
		"status": "product image deleted",
	})
}
