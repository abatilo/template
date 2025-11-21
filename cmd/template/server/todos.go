package server

import (
	"sync"
	"time"
)

type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"createdAt"`
}

type todoStore struct {
	mu    sync.RWMutex
	seq   int
	todos []Todo
}

func newTodoStore() *todoStore {
	return &todoStore{}
}

func (s *todoStore) All() []Todo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	copySlice := make([]Todo, len(s.todos))
	copy(copySlice, s.todos)
	return copySlice
}

func (s *todoStore) Create(title string) Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	todo := Todo{
		ID:        s.seq,
		Title:     title,
		Done:      false,
		CreatedAt: time.Now().UTC(),
	}
	s.todos = append(s.todos, todo)
	return todo
}

func (s *todoStore) Toggle(id int) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.todos {
		if s.todos[i].ID == id {
			s.todos[i].Done = !s.todos[i].Done
			return s.todos[i], true
		}
	}
	return Todo{}, false
}
