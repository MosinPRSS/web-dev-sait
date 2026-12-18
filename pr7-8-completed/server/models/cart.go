package models

import "gorm.io/gorm"

// Cart - корзина пользователя (One-to-One с User)
// Связана с товарами через позиции CartItem с количеством
type Cart struct {
	gorm.Model

	// Связь с пользователем (One-to-One)
	UserID uint  `json:"user_id" gorm:"uniqueIndex;not null"`
	User   *User `json:"user,omitempty" gorm:"foreignKey:UserID"`

	// Позиции корзины с количеством
	Items []CartItem `json:"items,omitempty" gorm:"foreignKey:CartID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	// Связь многие-ко-многим с товарами (через промежуточную таблицу cart_items)
	Products []Product `json:"products,omitempty" gorm:"many2many:cart_items;"`
}

// CartItem - позиция в корзине с количеством товара.
// Реализует бизнес-логику:
// В случае схожих товаров, их нужно суммировать:
// пила(запись) и пила(запись) = 2 пилы в корзине (Quantity = 2).
type CartItem struct {
	gorm.Model
	CartID    uint     `json:"cart_id" gorm:"index;not null"`
	Cart      *Cart    `json:"cart,omitempty" gorm:"foreignKey:CartID"`
	ProductID uint     `json:"product_id" gorm:"index;not null"`
	Product   *Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	Quantity  uint     `json:"quantity" gorm:"default:1;not null"`
}
