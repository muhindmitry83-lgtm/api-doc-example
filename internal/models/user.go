package models

// User представляет пользователя.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// CreateUserRequest используется для создания пользователя.
type CreateUserRequest struct {
	Name  string `json:"name" example:"Иван Иванов"`
	Email string `json:"email" example:"ivan@example.com"`
}

// UpdateUserRequest используется для обновления пользователя.
type UpdateUserRequest struct {
	Name  string `json:"name" example:"Пётр Петров"`
	Email string `json:"email" example:"petr@example.com"`
}
