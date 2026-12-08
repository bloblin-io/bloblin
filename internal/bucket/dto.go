package bucket

import "time"

type bucketNameDTO struct {
	Name string `json:"name" label:"Bucket name" validate:"notblank,min=4,max=25"`
}

type bucketDetailsDTO struct {
	ID        uint         `json:"id"`
	UserID    uint         `json:"-"`
	User      *bucketOwner `json:"user" gorm:"foreignKey:UserID;references:ID"`
	Name      string       `json:"name"`
	CreatedAt time.Time    `json:"createdAt"`
}

type bucketOwner struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}

func (bucketOwner) TableName() string {
	return "users"
}

type findAllBucketQueryDTO struct {
	Page   *int    `json:"page" label:"Page number" validate:"omitnil,gte=1"`
	Limit  *int    `json:"limit" label:"Results per page" validate:"omitnil,gte=1,lte=50"`
	Search *string `json:"search" label:"search filter" validate:"omitnil,min=1"`
	Sort   *string `json:"sort"`
}
