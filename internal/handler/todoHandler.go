package handler

import (
	"encoding/json"
	"net/http"

	"github.com/AdarshJha-1/Taskify/backend/config"
	"github.com/AdarshJha-1/Taskify/backend/internal/model"
	"github.com/AdarshJha-1/Taskify/backend/internal/repository"
	"github.com/AdarshJha-1/Taskify/backend/internal/response"
	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CreateTodos(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var todo model.Todo

	id := r.Context().Value(config.UserIDKey).(string)

	userId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		res := response.Response{Status: http.StatusBadRequest, Success: false, Message: "Invalid ID Formate", Data: map[string]interface{}{"error": err.Error()}}
		json.NewEncoder(w).Encode(res)
		return
	}

	err = json.NewDecoder(r.Body).Decode(&todo)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		res := response.Response{Status: http.StatusBadRequest, Success: false, Message: "Invalid input", Data: map[string]interface{}{"error": err.Error()}}
		json.NewEncoder(w).Encode(res)
		return
	}

	defer r.Body.Close()

	todo.Id = primitive.NewObjectID()
	todo.UserID = userId
	todo.IsCompleted = false

	result, err := repository.CreateTodoForAUser(todo)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		res := response.Response{Status: http.StatusInternalServerError, Success: false, Message: "Failed to create todo", Data: map[string]interface{}{"error": err.Error()}}
		json.NewEncoder(w).Encode(res)
		return
	}

	w.WriteHeader(http.StatusCreated)
	res := response.Response{Status: http.StatusCreated, Success: true, Message: "Todo created successfully", Data: map[string]interface{}{"data": result}}
	json.NewEncoder(w).Encode(res)
}

func GetTodo(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	var todos []model.Todo

	defer r.Body.Close()

	id := r.Context().Value(config.UserIDKey).(string)

	userId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		res := response.Response{Status: http.StatusBadRequest, Success: false, Message: "Invalid ID Formate", Data: map[string]interface{}{"error": err.Error()}}
		json.NewEncoder(w).Encode(res)
		return
	}

	todos, err = repository.GetTodosOfAUser(userId)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		res := response.Response{Status: http.StatusNotFound, Success: false, Message: "Todos Not Found", Data: map[string]interface{}{"error": err.Error()}}
		json.NewEncoder(w).Encode(res)
		return
	}
	if len(todos) == 0 {
		w.WriteHeader(http.StatusOK)
		res := response.Response{Status: http.StatusOK, Success: true, Message: "No todos present, create one", Data: map[string]interface{}{"error": err}}
		json.NewEncoder(w).Encode(res)
		return
	}

	w.WriteHeader(http.StatusOK)
	res := response.Response{Status: http.StatusOK, Success: true, Message: "Todos Founded", Data: map[string]interface{}{"todos": todos}}
	json.NewEncoder(w).Encode(res)
}

func DeleteTodo(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	defer r.Body.Close()

	id := r.Context().Value(config.UserIDKey).(string)

	userId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		res := response.Response{Status: http.StatusBadRequest, Success: false, Message: "Invalid ID Formate", Data: map[string]interface{}{"error": err.Error()}}
		json.NewEncoder(w).Encode(res)
		return
	}
	todoId, err := primitive.ObjectIDFromHex(mux.Vars(r)["id"])
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		res := response.Response{Status: http.StatusBadRequest, Success: false, Message: "Invalid ID Formate", Data: map[string]interface{}{"error": err.Error()}}
		json.NewEncoder(w).Encode(res)
		return
	}

	result, err := repository.DeleteTodoOfAUser(userId, todoId)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		res := response.Response{Status: http.StatusNotFound, Success: false, Message: "Todos Not Found", Data: map[string]interface{}{"error": err.Error()}}
		json.NewEncoder(w).Encode(res)
		return
	}
	if result == 0 {
		w.WriteHeader(http.StatusOK)
		res := response.Response{Status: http.StatusOK, Success: true, Message: "No todo found to delete with this id", Data: map[string]interface{}{"error": err}}
		json.NewEncoder(w).Encode(res)
		return
	}

	w.WriteHeader(http.StatusOK)
	res := response.Response{Status: http.StatusOK, Success: true, Message: "Todos Deleted Successfully", Data: map[string]interface{}{"todos deleted": result}}
	json.NewEncoder(w).Encode(res)
}

func ToggleIsCompletedTodo(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	defer r.Body.Close()

	id := r.Context().Value(config.UserIDKey).(string)

	userId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		res := response.Response{Status: http.StatusBadRequest, Success: false, Message: "Invalid ID Formate", Data: map[string]interface{}{"error": err}}
		json.NewEncoder(w).Encode(res)
		return
	}

	todoId, err := primitive.ObjectIDFromHex(mux.Vars(r)["id"])
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		res := response.Response{Status: http.StatusBadRequest, Success: false, Message: "Invalid ID Formate", Data: map[string]interface{}{"error": err}}
		json.NewEncoder(w).Encode(res)
		return
	}

	result, err := repository.UpdateIsCompleted(userId, todoId)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		res := response.Response{Status: http.StatusNotFound, Success: false, Message: "Todos Not Found", Data: map[string]interface{}{"error": err}}
		json.NewEncoder(w).Encode(res)
		return
	}
	if result == 0 {
		w.WriteHeader(http.StatusOK)
		res := response.Response{Status: http.StatusOK, Success: true, Message: "No todo found to toggle with this id", Data: map[string]interface{}{"error": err}}
		json.NewEncoder(w).Encode(res)
		return
	}

	w.WriteHeader(http.StatusOK)
	res := response.Response{Status: http.StatusOK, Success: true, Message: "Todos Updated Successfully", Data: map[string]interface{}{"todos updated": result}}
	json.NewEncoder(w).Encode(res)
}
