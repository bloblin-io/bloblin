package bucket

type bucketNameDTO struct {
	Name string `json:"name" validate:"notblank,min=4,max=25"`
}

type findAllBucketQueryDTO struct {
	Page  *int    `json:"page" validate:"omitnil,gte=1"`
	Limit *int    `json:"limit" validate:"omitnil,gte=1,lte=50"`
	Name  *string `json:"name" validate:"omitnil,min=1"`
}
