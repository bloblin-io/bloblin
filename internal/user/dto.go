package user

type signupDTO struct {
	Username string `json:"username" validate:"notblank,max=64"`
	Password string `json:"password" validate:"notblank,min=15,max=128"`
}

type loginDTO struct {
	Username string `json:"username" validate:"notblank,max=64"`
	Password string `json:"password" validate:"required,max=128"`
}

type sessionResponse struct {
	User        *User  `json:"user"`
	AccessToken string `json:"accessToken"`
}
