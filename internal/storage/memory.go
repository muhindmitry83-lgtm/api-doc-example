package storage

import "api-doc-example/internal/models"

var Users = []models.User{
	{
		ID:    1,
		Name:  "Администратор",
		Email: "admin@example.com",
	},
}

var Todos = []models.Todo{
	{
		ID:        1,
		Title:     "Первая задача",
		Completed: false,
	},
}

var NextUserID = 2
var NextTodoID = 2
