package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	CategoryFurniture    = "мебель"
	CategoryElectronics  = "техника"
	CategoryClothes      = "одежда"
	CategoryKids         = "детское"
	CategoryConstruction = "стройматериалы"
	CategoryOther        = "другое"
)

type Listing struct {
	ID          uuid.UUID `db:"id"          json:"id"`
	UserID      uuid.UUID `db:"user_id"     json:"user_id"`
	Title       string    `db:"title"       json:"title"`
	Description string    `db:"description" json:"description"`
	Category    string    `db:"category"    json:"category"`
	City        string    `db:"city"        json:"city"`
	District    string    `db:"district"    json:"district"`
	Photos      []string  `db:"photos"      json:"photos"`
	IsActive    bool      `db:"is_active"   json:"is_active"`
	CreatedAt   time.Time `db:"created_at"  json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"  json:"updated_at"`
}

func IsValidCategory(category string) bool {
	switch category {
	case CategoryFurniture, CategoryElectronics, CategoryClothes,
		CategoryKids, CategoryConstruction, CategoryOther:
		return true
	}
	return false
}
