package models

import "time"

// Todo представляет задачу пользователя.
type Todo struct {
	ID          int       `json:"id" example:"1"`
	UserID      int       `json:"user_id" example:"1"`
	Title       string    `json:"title" example:"Купить продукты"`
	Description string    `json:"description" example:"Молоко, хлеб, сыр"`
	Done        bool      `json:"done" example:"false"`
	CreatedAt   time.Time `json:"created_at" example:"2026-07-02T12:00:00Z"`
	UpdatedAt   time.Time `json:"updated_at" example:"2026-07-02T13:00:00Z"`
}

// CreateTodoRequest содержит данные для создания задачи.
type CreateTodoRequest struct {
	UserID      int    `json:"user_id" validate:"required" example:"1"`
	Title       string `json:"title" validate:"required,max=200" example:"Купить продукты"`
	Description string `json:"description" validate:"max=1000" example:"Молоко, хлеб, сыр"`
	Done        bool   `json:"done" example:"false"`
}

// UpdateTodoRequest содержит данные для обновления задачи.
type UpdateTodoRequest struct {
	Title       *string `json:"title,omitempty" validate:"omitempty,max=200" example:"Купить продукты"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=1000" example:"Молоко, хлеб, сыр"`
	Done        *bool   `json:"done,omitempty" example:"true"`
}
