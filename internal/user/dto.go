package user

type signupDTO struct {
	Username string `json:"username" label:"Username" validate:"notblank,max=20,lowercase"`
	Password string `json:"password" label:"Password" validate:"notblank,min=8,max=20"`
}

type loginDTO struct {
	Username string `json:"username" label:"Username" validate:"notblank,max=64"`
	Password string `json:"password" label:"Password" validate:"required,max=20"`
}

type resetPasswordDTO struct {
	CurrentPassword string `json:"currentPassword" label:"Current password" validate:"required,max=20"`
	NewPassword     string `json:"newPassword" label:"New password" validate:"notblank,min=8,max=20"`
}

type sessionResponse struct {
	User        *User  `json:"user"`
	AccessToken string `json:"accessToken"`
}

type messageResponse struct {
	Message string `json:"message"`
}
