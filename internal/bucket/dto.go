package bucket

type bucketNameDTO struct {
	Name string `json:"name" validate:"notblank,min=4,max=25"`
}
