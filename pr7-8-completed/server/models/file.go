package models

import "gorm.io/gorm"

// Image - базовая структура для хранения метаданных изображений
type Image struct {
	gorm.Model
	Filename string `json:"filename" gorm:"not null"`
	Filepath string `json:"filepath" gorm:"not null"`
	Width    uint16 `json:"width"`
	Height   uint16 `json:"height"`
}

// UserImage - аватары пользователей (связь One-to-One / Many-to-One с User)
type UserImage struct {
	Image
	UserID uint  `json:"user_id" gorm:"index;not null"`
	User   *User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// ProductImage - изображения товаров (галерея и превью, One(Product)-To-Many(ProductImage))
type ProductImage struct {
	Image
	ProductID uint     `json:"product_id" gorm:"index;not null"`
	Product   *Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	IsPrimary bool     `json:"is_primary" gorm:"default:false"`
}
