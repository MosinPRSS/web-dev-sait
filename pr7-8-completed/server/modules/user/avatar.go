package user

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"web_dev/db"
	"web_dev/middleware"
	"web_dev/models"
	"web_dev/modules/media"

	"github.com/gofiber/fiber/v3"
)

// maxAvatarSize - maxSize of an avatar file
const maxAvatarSize = 5 * 1024 * 1024 // 5 MB

// UploadAvatar - POST /api/user/me/avatar
//
// @Summary     Upload avatar
// @Description Accepts multipart/form-data with a "file" field, saves it to the server
// @Description (MEDIA_DIR/avatars) and sets it as the user's avatar. A new upload replaces the old one.
// @Description Allowed formats: png, jpeg, gif; size up to 5 MB.
// @Tags        avatar
// @Security    BearerAuth
// @Accept      multipart/form-data
// @Produce     json
// @Param       file formData file true "Avatar image (png, jpeg, gif)"
// @Success     201 {object} models.UserImage "Avatar uploaded"
// @Failure     400 {object} ErrorResponse "File is missing, too large, or not an image"
// @Failure     401 {object} ErrorResponse "JWT is missing, invalid, or expired"
// @Failure     500 {object} ErrorResponse "Server error"
// @Router      /api/user/me/avatar [post]
func UploadAvatar(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}
	userID := middleware.AuthUserID(c)

	file, err := c.FormFile("file")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "field 'file' with image is required")
	}
	if file.Size > maxAvatarSize {
		return fiber.NewError(fiber.StatusBadRequest, "avatar file must be at most 5 MB")
	}

	// multipart.FileHeader reads completely: it will be needed for image verification and saving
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
		return err // already returns 415 via fiber.NewError
	}

	// new file: avatar_<userId>.<ext> - overwrites the old avatar of the same format
	filename := fmt.Sprintf("avatar_%d.%s", userID, config.Format)
	dst := filepath.Join(media.Subdir(media.DirAvatars), filename)
	if err := os.WriteFile(dst, raw, 0o644); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to store avatar file")
	}
	// avatars of a different format remain as orphans only in case of a temporary write failure, so we clean up the file system
	cleanupAvatarFiles(userID, filename)

	// documentation: earlier rows will not be deleted, history will be available in the database
	if err := db.DBConn.Where("user_id = ?", userID).Delete(&models.UserImage{}).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to update avatar records")
	}

	avatar := &models.UserImage{
		Image: models.Image{
			Filename: filename,
			Filepath: avatarsPublicURL(filename),
			Width:    config.Width,
			Height:   config.Height,
		},
		UserID: userID,
	}
	if err := db.DBConn.Create(avatar).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to save avatar")
	}

	return c.Status(fiber.StatusCreated).JSON(avatar)
}

// DeleteAvatar - DELETE /api/user/me/avatar
//
// @Summary     Delete avatar
// @Description Deletes the avatar record (soft-delete in the database) and file from the server.
// @Tags        avatar
// @Security    BearerAuth
// @Produce     json
// @Success     200 {object} fiber.Map "Avatar deleted"
// @Failure     401 {object} ErrorResponse "JWT is missing, invalid, or expired"
// @Failure     500 {object} ErrorResponse "Server error"
// @Router      /api/user/me/avatar [delete]
func DeleteAvatar(c fiber.Ctx) error {
	if db.DBConn == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "database is not ready")
	}
	userID := middleware.AuthUserID(c)

	if err := db.DBConn.Where("user_id = ?", userID).Delete(&models.UserImage{}).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to delete avatar")
	}
	cleanupAvatarFiles(userID, "")

	return c.JSON(fiber.Map{
		"status": "avatar deleted",
	})
}

// avatarsPublicURL - public URL of the file for /media/ responses
func avatarsPublicURL(filename string) string {
	return "/media/" + media.DirAvatars + "/" + filename
}

// cleanupAvatarFiles - removes all user avatar files from the server.
// keep - a file that should not be deleted (freshly saved)
func cleanupAvatarFiles(userID uint, keep string) {
	pattern := filepath.Join(media.Subdir(media.DirAvatars), fmt.Sprintf("avatar_%d.*", userID))
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return
	}
	for _, path := range matches {
		if keep != "" && strings.HasSuffix(path, keep) {
			continue
		}
		_ = os.Remove(path)
	}
}
