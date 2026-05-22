package model

type RegisterRequest struct {
	Phone    string `json:"phone" example:"+998901234567"`
	Password string `json:"password" example:"secret123"`
	Role     string `json:"role" enums:"client,master" example:"client"`
}

type LoginRequest struct {
	Phone    string `json:"phone" example:"+998901234567"`
	Password string `json:"password" example:"secret123"`
}

type AuthResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type" example:"Bearer"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"invalid request"`
}

type MessageResponse struct {
	Message string `json:"message" example:"user registered"`
}
