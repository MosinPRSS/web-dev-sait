package models

import "gorm.io/gorm"

// Favorite - избранный товар пользователя
// (кнопка "Добавить в избранное" на странице товара).
// Уникальная пара (user_id, product_id): у пользователя нет дубликатов
type Favorite struct {
	gorm.Model
	UserID    uint `json:"user_id" gorm:"uniqueIndex:favorite_user_product;not null"`
	ProductID uint `json:"product_id" gorm:"uniqueIndex:favorite_user_product;not null"`

	Product *Product `json:"product,omitempty" gorm:"foreignKey:ProductID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
