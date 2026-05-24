package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username     string `json:"username" gorm:"column:username;uniqueIndex;not null"`
	PasswordHash string `json:"-" gorm:"column:password_hash;not null"`
	Email        string `json:"email" gorm:"column:email;uniqueIndex"`
	Roles        []Role `json:"roles" gorm:"many2many:user_roles;"`
}

type Role struct {
	gorm.Model
	RoleName    string       `json:"roleName" gorm:"column:role_name;uniqueIndex;not null"`
	Permissions []Permission `json:"permissions" gorm:"many2many:role_permissions;"`
}

type Permission struct {
	gorm.Model
	FeatureName string `json:"featureName" gorm:"column:feature_name;uniqueIndex;not null"`
	CanModify   bool   `json:"canModify" gorm:"column:can_modify;default:false"`
	CanDelete   bool   `json:"canDelete" gorm:"column:can_delete;default:false"`
	CanExport   bool   `json:"canExport" gorm:"column:can_export;default:false"`
}

type UserToken struct {
	gorm.Model
	TokenHash string    `json:"-" gorm:"column:token_hash;uniqueIndex;not null"`
	UserID    uint      `json:"userId" gorm:"column:user_id;not null"`
	LoginIP   string    `json:"loginIp" gorm:"column:login_ip"`
	ExpiresAt time.Time `json:"expiresAt" gorm:"column:expires_at;not null"`
}
