package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"api-doc-example/internal/models"
	"api-doc-example/internal/storage"

	"github.com/go-chi/chi/v5"
)

// GetUsers godoc
//
//	@Summary		Получить список пользователей
//	@Description	Возвращает список всех пользователей
//	@Tags			users
//	@Produce		json
//	@Success		200	{array}	models.User
//	@Router			/users [get]
func GetUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(storage.Users)
}

// CreateUser godoc
//
//	@Summary		Создать пользователя
//	@Description	Создает нового пользователя
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			user	body		models.CreateUserRequest	true	"Пользователь"
//	@Success		201		{object}	models.User
//	@Failure		400		{object}	models.SuccessResponse
//	@Router			/users [post]
func CreateUser(w http.ResponseWriter, r *http.Request) {

	var req models.CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	user := models.User{
		ID: storage.NextUserID,
		Name: req.Name,
		Email: req.Email,
	}

	storage.NextUserID++
	storage.Users = append(storage.Users, user)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(user)
}

// UpdateUser godoc
//
//	@Summary		Обновить пользователя
//	@Description	Обновляет пользователя по ID
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int							true	"ID"
//	@Param			user	body		models.UpdateUserRequest	true	"Пользователь"
//	@Success		200		{object}	models.User
//	@Failure		404		{object}	models.SuccessResponse
//	@Router			/users/{id} [put]
func UpdateUser(w http.ResponseWriter, r *http.Request) {

	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	var req models.UpdateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for i := range storage.Users {

		if storage.Users[i].ID == id {

			storage.Users[i].Name = req.Name
			storage.Users[i].Email = req.Email

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(storage.Users[i])

			return
		}
	}

	http.Error(w, "User not found", http.StatusNotFound)
}

// DeleteUser godoc
//
//	@Summary		Удалить пользователя
//	@Description	Удаляет пользователя
//	@Tags			users
//	@Produce		json
//	@Param			id	path	int	true	"ID"
//	@Success		200	{object}	models.SuccessResponse
//	@Failure		404	{object}	models.SuccessResponse
//	@Router			/users/{id} [delete]
func DeleteUser(w http.ResponseWriter, r *http.Request) {

	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	for i := range storage.Users {

		if storage.Users[i].ID == id {

			storage.Users = append(storage.Users[:i], storage.Users[i+1:]...)

			json.NewEncoder(w).Encode(models.SuccessResponse{
				Message: "User deleted",
			})

			return
		}
	}

	http.Error(w, "User not found", http.StatusNotFound)
}
