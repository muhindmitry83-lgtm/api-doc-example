package models

// Todo представляет задачу.
type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title" example:"Купить молоко"`
	Completed bool   `json:"completed" example:"false"`
}
