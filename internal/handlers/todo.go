package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"api-doc-example/internal/models"
	"api-doc-example/internal/storage"

	"github.com/go-chi/chi/v5"
)

// GetTodos godoc
//
// @Summary Получить список задач
// @Description Возвращает все задачи
// @Tags todos
// @Produce json
// @Success 200 {array} models.Todo
// @Router /todos [get]
func GetTodos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(storage.Todos)
}

// CreateTodo godoc
//
// @Summary Создать задачу
// @Description Создает новую задачу
// @Tags todos
// @Accept json
// @Produce json
// @Param todo body models.Todo true "Задача"
// @Success 201 {object} models.Todo
// @Router /todos [post]
func CreateTodo(w http.ResponseWriter, r *http.Request) {

	var todo models.Todo

	if err := json.NewDecoder(r.Body).Decode(&todo); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	todo.ID = storage.NextTodoID
	storage.NextTodoID++

	storage.Todos = append(storage.Todos, todo)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)
}

// UpdateTodo godoc
//
// @Summary Обновить задачу
// @Description Обновляет задачу
// @Tags todos
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param todo body models.Todo true "Задача"
// @Success 200 {object} models.Todo
// @Failure 404 {object} models.SuccessResponse
// @Router /todos/{id} [put]
func UpdateTodo(w http.ResponseWriter, r *http.Request) {

	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	var todo models.Todo

	if err := json.NewDecoder(r.Body).Decode(&todo); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for i := range storage.Todos {

		if storage.Todos[i].ID == id {

			todo.ID = id
			storage.Todos[i] = todo

			json.NewEncoder(w).Encode(todo)
			return
		}
	}

	http.Error(w, "Todo not found", http.StatusNotFound)
}

// DeleteTodo godoc
//
// @Summary Удалить задачу
// @Description Удаляет задачу
// @Tags todos
// @Produce json
// @Param id path int true "ID"
// @Success 200 {object} models.SuccessResponse
// @Failure 404 {object} models.SuccessResponse
// @Router /todos/{id} [delete]
func DeleteTodo(w http.ResponseWriter, r *http.Request) {

	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	for i := range storage.Todos {

		if storage.Todos[i].ID == id {

			storage.Todos = append(storage.Todos[:i], storage.Todos[i+1:]...)

			json.NewEncoder(w).Encode(models.SuccessResponse{
				Message: "Todo deleted",
			})

			return
		}
	}

	http.Error(w, "Todo not found", http.StatusNotFound)
}
