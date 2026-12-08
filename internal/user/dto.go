package user

type signupDTO struct {
	Username string `json:"username" label:"Username" validate:"notblank,max=20,lowercase"`
	Password string `json:"password" label:"Password" validate:"notblank,min=8,max=20"`
}

type loginDTO struct {
	Username string `json:"username" label:"Username" validate:"notblank,max=64"`
	Password string `json:"password" label:"Password" validate:"required,max=20"`
}

type sessionResponse struct {
	User        *User  `json:"user"`
	AccessToken string `json:"accessToken"`
}
