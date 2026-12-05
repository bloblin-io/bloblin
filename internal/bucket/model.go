package bucket

import "time"

type Bucket struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"not null;uniqueIndex"`
	CreatedAt time.Time `json:"createdAt"`
	IsPublic    bool      `json:"public" gorm:"default:false"`
}
