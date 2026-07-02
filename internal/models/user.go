package models

import "time"

// User представляет пользователя системы.
type User struct {
	ID        int       `json:"id" example:"1"`
	Email     string    `json:"email" example:"ivan@example.com"`
	Name      string    `json:"name" example:"Иван Иванов"`
	CreatedAt time.Time `json:"created_at" example:"2026-07-02T12:00:00Z"`
}

// CreateUserRequest содержит данные для создания пользователя.
type CreateUserRequest struct {
	Email string `json:"email" validate:"required,email" example:"ivan@example.com"`
	Name  string `json:"name" validate:"required,max=100" example:"Иван Иванов"`
}

// UpdateUserRequest содержит данные для обновления пользователя.
type UpdateUserRequest struct {
	Email *string `json:"email,omitempty" validate:"omitempty,email" example:"new@example.com"`
	Name  *string `json:"name,omitempty" validate:"omitempty,max=100" example:"Новое имя"`
}

// ErrorResponse описывает ошибку API.
type ErrorResponse struct {
	Error   string `json:"error" example:"NOT_FOUND"`
	Message string `json:"message" example:"Пользователь не найден"`
}

// SuccessResponse описывает успешный ответ API.
type SuccessResponse struct {
	Success bool `json:"success" example:"true"`
	Data    any  `json:"data,omitempty"`
}
