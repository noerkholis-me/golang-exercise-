package service

import (
	"errors"
	"todo-api/model"
)

type TodoService interface {
	GetAll(completed *bool) []model.Todo
	GetByID(id int) (model.Todo, error)
	Create(todo model.Todo) (model.Todo, error)
	UpdateByID(id int, todo model.Todo) (model.Todo, error)
	DeleteByID(id int) error
}

type todoService struct {
	todos []model.Todo
	nextID int
}

func NewTodoService() TodoService {
	return  &todoService{nextID: 1}
}

func (s *todoService) GetAll(completed *bool) []model.Todo {
	var filteredTodos []model.Todo
	for _, t := range s.todos {
		if completed == nil || t.Completed == *completed {
			filteredTodos = append(filteredTodos, t)
		}
	}
	return filteredTodos
}

func (s *todoService) GetByID(id int) (model.Todo, error) {
	for _, t := range s.todos {
		if t.ID == id {
			return  t, nil
		}
	}

	return  model.Todo{}, errors.New("Todo Not Found")
}

func (s *todoService) Create(todo model.Todo) (model.Todo, error) {
	todo.ID = s.nextID
	s.nextID++
	s.todos = append(s.todos, todo)
	return todo, nil
}

func (s *todoService) UpdateByID(id int, todo model.Todo) (model.Todo, error) {
	for i, t := range s.todos {
		if t.ID == id {
			s.todos[i].Completed = todo.Completed
			return  s.todos[i], nil
		}
	}

	return  model.Todo{}, errors.New("Todo Not Found")
}

func (s *todoService) DeleteByID(id int) error {
	for i, todo := range s.todos {
		if todo.ID == id {
			s.todos = append(s.todos[:i], s.todos[i+1:]... )
			return  nil
		}
	}

	return  errors.New("Todo Not found")
}


