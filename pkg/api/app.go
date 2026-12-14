package api

import (
	"go1f/pkg/db"

	"github.com/go-chi/chi/v5"
)

type Server struct {
	store *db.Store
}

func NewServer(store *db.Store) *Server {
	return &Server{store: store}
}

func (s *Server) Init(r chi.Router) {
	r.Post("/api/signin", signIn)
	r.Get("/api/nextdate", getNextDate)

	r.Group(func(r chi.Router) {
		r.Use(Auth)

		r.Get("/api/tasks", s.listTasks)
		r.Get("/api/task", s.getTask)
		r.Post("/api/task", s.createTask)
		r.Delete("/api/task", s.deleteTask)
		r.Put("/api/task", s.updateTask)
		r.Post("/api/task/done", s.completeTask)
	})
}
