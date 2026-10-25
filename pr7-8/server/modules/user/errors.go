package user

// ErrorResponse - единый формат тела ошибок API (см. ErrorHandler в main.go)
type ErrorResponse struct {
	Error string `json:"error" example:"incorrect email or password"`
}
