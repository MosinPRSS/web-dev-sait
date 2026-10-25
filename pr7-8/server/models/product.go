package models

import (
	"gorm.io/gorm"
)

// Product - товар интернет-магазина строительных материалов и инструментов "Материал Экспресс"
type Product struct {
	gorm.Model
	Name         string  `json:"name" gorm:"not null"`
	Slug         string  `json:"slug" gorm:"index"`
	Description  string  `json:"description"`
	Price        float64 `json:"price" gorm:"not null;default:0"`
	Unit         string  `json:"unit" gorm:"default:'шт.'"` // единица измерения: шт., ед., м2, уп.
	Brand        string  `json:"brand" gorm:"index"`
	InStock      bool    `json:"in_stock" gorm:"default:true"`
	Stock        int     `json:"stock" gorm:"default:0"`
	DeliveryInfo string  `json:"delivery_info" gorm:"default:'Доставим завтра'"`

	// Связь с категорией (Many-to-One: Product принадлежит Category)
	CategoryID *uint     `json:"category_id,omitempty" gorm:"index"`
	Category   *Category `json:"category,omitempty" gorm:"foreignKey:CategoryID"`

	// Связь с характеристиками (One-to-Many: у товара много Attr)
	Attrs []Attr `json:"attrs,omitempty" gorm:"foreignKey:ProductID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	// Связь с изображениями (One-to-Many: у товара много ProductImage)
	Images []ProductImage `json:"images,omitempty" gorm:"foreignKey:ProductID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
