package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	RoleClient = "client"
	RoleMaster = "master"
)

type User struct {
	ID           uuid.UUID `db:"id" json:"id"`
	Phone        string    `db:"phone" json:"phone"`
	PasswordHash string    `db:"password_hash" json:"-"`
	Role         string    `db:"role" json:"role"`
	Name         string    `db:"name" json:"name"`
	Avatar       string    `db:"avatar" json:"avatar"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

func IsValidRole(role string) bool {
	return role == RoleClient || role == RoleMaster
}
