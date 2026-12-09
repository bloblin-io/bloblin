package user

import (
	"time"

	"github.com/bloblin-io/bloblin/internal/bucket"
)

type User struct {
	ID           uint            `json:"id" gorm:"primaryKey"`
	Username     string          `json:"username" gorm:"not null;uniqueIndex"`
	PasswordHash string          `json:"-" gorm:"column:password"`
	CreatedAt    time.Time       `json:"createdAt"`
	LastLogoutAt *time.Time      `json:"lastLogoutAt,omitempty"`
	Buckets      []bucket.Bucket `json:"buckets,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT"`
}

type RefreshToken struct {
	TokenHash string `gorm:"primaryKey"`
	UserID    uint   `gorm:"not null;index"`
	ExpiresAt int64  `gorm:"not null"`
	User      User   `gorm:"constraint:OnDelete:CASCADE"`
}
