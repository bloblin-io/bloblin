package bucket

type CreateBucketDTO struct {
	Name     string `json:"name" validate:"notblank,min=4,max=25"`
	IsPublic bool   `json:"public"`
}

type UpdateBucketDTO struct {
	Name     *string `json:"name" validate:"required_without=IsPublic,omitempty,notblank,min=4,max=25"`
	IsPublic *bool   `json:"public"`
}
