package user

import (
	"time"

	"object-storage/internal/bucket"
)

type User struct {
	ID           uint            `json:"id" gorm:"primaryKey"`
	Username     string          `json:"username" gorm:"not null;uniqueIndex"`
	PasswordHash string          `json:"-" gorm:"column:password"`
	CreatedAt    time.Time       `json:"createdAt"`
	Buckets      []bucket.Bucket `json:"buckets,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT"`
}
