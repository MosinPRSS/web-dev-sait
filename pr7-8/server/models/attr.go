package models

import "gorm.io/gorm"

// Attr - атрибуты (характеристики) товара (мощность, диаметр диска, вес, плавный пуск и т.д.)
// Связь: One(Product)-To-Many(Attr)
type Attr struct {
	gorm.Model
	Name  string `json:"name" gorm:"not null"`
	Value string `json:"value" gorm:"not null"`

	ProductID uint     `json:"product_id" gorm:"index;not null"`
	Product   *Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
}
