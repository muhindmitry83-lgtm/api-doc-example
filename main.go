package main

import (
	"net/http"

	_ "api-doc-example/docs"
	"api-doc-example/internal/handlers"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Todo API
// @version 1.0
// @description REST API для пользователей и задач
// @host localhost:8080
// @BasePath /
func main() {

	r := chi.NewRouter()

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Route("/users", func(r chi.Router) {
		r.Get("/", handlers.GetUsers)
		r.Post("/", handlers.CreateUser)
		r.Put("/{id}", handlers.UpdateUser)
		r.Delete("/{id}", handlers.DeleteUser)
	})

	r.Route("/todos", func(r chi.Router) {
		r.Get("/", handlers.GetTodos)
		r.Post("/", handlers.CreateTodo)
		r.Put("/{id}", handlers.UpdateTodo)
		r.Delete("/{id}", handlers.DeleteTodo)
	})

	http.ListenAndServe(":8080", r)
}
