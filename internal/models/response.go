package models

// SuccessResponse используется для успешных ответов API.
type SuccessResponse struct {
	Message string `json:"message" example:"Операция выполнена успешно"`
}
