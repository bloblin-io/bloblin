package bucket

type bucketNameDTO struct {
	Name string `json:"name" label:"Bucket name" validate:"notblank,min=4,max=25"`
}

type findAllBucketQueryDTO struct {
	Page  *int    `json:"page" label:"Page number" validate:"omitnil,gte=1"`
	Limit *int    `json:"limit" label:"Results per page" validate:"omitnil,gte=1,lte=50"`
	Name  *string `json:"name" label:"Name filter" validate:"omitnil,min=1"`
}
