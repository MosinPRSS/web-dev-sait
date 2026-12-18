package models

import "gorm.io/gorm"

// User - модель пользователя системы
type User struct {
	gorm.Model
	Name     string `json:"name" gorm:"not null"`
	Email    string `json:"email" gorm:"uniqueIndex;not null"`
	Password string `json:"-" gorm:"not null"`                    // хэш пароля, скрыт из JSON
	Role     string `json:"role" gorm:"default:'buyer';not null"` // buyer, seller, admin

	// Связи
	Cart   *Cart      `json:"cart,omitempty" gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Avatar *UserImage `json:"avatar,omitempty" gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}
