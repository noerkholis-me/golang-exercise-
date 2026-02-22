package main

import (
	"fmt"
	"net/http"
	"todo-api/handler"
	"todo-api/service"
)

func main() {
	svc := service.NewTodoService()
	h := handler.NewTodoHandler(svc)

	http.HandleFunc("/todos", func(w http.ResponseWriter, r *http.Request) {
		switch  r.Method {
		case http.MethodGet:
			h.GetAll(w, r)
		case http.MethodPost:
			h.Create(w, r)
		default: 
			handler.JSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/todos/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.GetByID(w, r)
		case http.MethodPut:
			h.UpdateByID(w, r)
		case http.MethodDelete:
			h.DeleteByID(w, r)
		default: 
			handler.JSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})


	fmt.Println("Server berjalan di http://localhost:8081")
	http.ListenAndServe(":8081", nil)
}