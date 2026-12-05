package bucket

type CreateBucketDTO struct {
	Name     string `json:"name"`
	IsPublic bool   `json:"public"`
}
