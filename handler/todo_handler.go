package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"todo-api/model"
	"todo-api/service"
)

type TodoHandler struct {
	service service.TodoService
}

func NewTodoHandler(s service.TodoService) *TodoHandler {
	return  &TodoHandler{service: s}
}

func (h *TodoHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	fmt.Println("GET ALL")
	var completedPtr *bool
	query := r.URL.Query()
	queryCompleted := query.Get("completed")


	if queryCompleted != "" {
		completedVal, err := strconv.ParseBool(queryCompleted)
		if err != nil {
			JSONError(w, "Invalid completed value", http.StatusBadRequest)
			return
		}
		completedPtr = &completedVal
	}

	todos := h.service.GetAll(completedPtr)
	JSONResponse(w, todos, http.StatusOK)
}

func (h *TodoHandler) GetByID(w http.ResponseWriter, r *http.Request)  {
	parts := strings.Split(r.URL.Path, "/")
	id, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		JSONError(w, "Invalid Id", http.StatusBadRequest)
		return
	}
	
	todo, err := h.service.GetByID(id)
	if err != nil {
		JSONError(w, err.Error(), http.StatusNotFound)
		return
	}
	
	JSONResponse(w, todo, http.StatusOK)
}


func (h *TodoHandler) Create(w http.ResponseWriter, r *http.Request)  {
	var todo model.Todo
	err := json.NewDecoder(r.Body).Decode(&todo)
	
	if err != nil {
		JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if todo.Title == "" {
		JSONError(w, "title is required", http.StatusBadRequest)
		return
	}

	
	createdTodo, err := h.service.Create(todo)
	if err != nil {
		JSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	JSONResponse(w, createdTodo, http.StatusCreated)
}


func (h *TodoHandler) UpdateByID(w http.ResponseWriter, r *http.Request)  {
	parts := strings.Split(r.URL.Path, "/")
	id, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		JSONError(w, "Invalid Id", http.StatusBadRequest)
		return
	}

	var todo model.Todo
	if err := json.NewDecoder(r.Body).Decode(&todo); err != nil {
		JSONError(w, "Invalid body", http.StatusBadRequest)
		return
	}
	
	updatedTodo, err := h.service.UpdateByID(id, todo)
	if err != nil {
		JSONError(w, err.Error(), http.StatusNotFound)
		return
	}
	JSONResponse(w, updatedTodo, http.StatusAccepted)
}

func (h *TodoHandler) DeleteByID(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r)
	if err != nil {
		JSONError(w, "Invalid Id", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteByID(id); err != nil {
		JSONError(w, err.Error(), http.StatusNotFound)
	}

	w.WriteHeader(http.StatusNoContent)
}

func extractID(r *http.Request) (int, error) {
	parts := strings.Split(r.URL.Path, "/")
	return strconv.Atoi(parts[len(parts)-1])
}