package models

import (
	"gorm.io/gorm"
)

type Todo struct {
	// gorm.ModelはID(unique)、CreatedAt、UpdatedAt、DeletedAtを含む構造体。
	gorm.Model
	Title string `json:"title"`
}
