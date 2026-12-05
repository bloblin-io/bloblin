package bucket

type CreateBucketDTO struct {
	Name     string `json:"name" validate:"notblank,min=4,max=25"`
	IsPublic bool   `json:"public"`
}
