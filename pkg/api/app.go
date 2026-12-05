package api

import (
	"github.com/go-chi/chi/v5"
)

func Init(r chi.Router) {
	r.Post("/api/signin", signIn)
	r.Get("/api/nextdate", getNextDate)

	r.Group(func(r chi.Router) {
		r.Use(Auth)

		r.Get("/api/tasks", listTasks)
		r.Get("/api/task", getTask)
		r.Post("/api/task", createTask)
		r.Delete("/api/task", deleteTask)
		r.Put("/api/task", updateTask)
		r.Post("/api/task/done", completeTask)
	})
}
