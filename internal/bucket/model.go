package bucket

import "gorm.io/gorm"

type Bucket struct {
	gorm.Model
	name string ``
}