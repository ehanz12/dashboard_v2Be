package requests

// payload untuk register user baru
type RegisterRequest struct {
	Name     string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	NomorHP  string `json:"nomor_hp" validate:"required"`
	Bio      string `json:"bio"`
}

//payload untuk user login
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type EditRequest struct {
	Name    string `json:"name" validate:"required"`
	Email   string `json:"email" validate:"required,email"`
	NomorHP string `json:"nomor_hp" validate:"required"`
	Bio     string `json:"bio"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=6"`
}

// payload for google id token sign-in/register
type GoogleAuthRequest struct {
	IDToken string `json:"id_token" validate:"required"`
}

// payload for email verification
type VerifyEmailRequest struct {
	Email            string `json:"email" validate:"required,email"`
	VerificationCode string `json:"verification_code" validate:"required"`
}

//payload untuk forgot password
type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// payload untuk reset password
type ResetPasswordRequest struct {
	Email       string `json:"email" validate:"required,email"`
	Code        string `json:"code" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=6"`
}

