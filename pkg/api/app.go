package api

import (
	"github.com/go-chi/chi/v5"
)

func Init(r chi.Router) {
	r.Post("/api/signin", signInHandler)
	r.Get("/api/nextdate", nextDateHandler)

	r.Group(func(r chi.Router) {
		r.Use(Auth)

		r.Get("/api/tasks", tasksHandler)
		r.Get("/api/task", getTaskHandler)
		r.Post("/api/task", addTaskHandler)
		r.Delete("/api/task", deleteTaskHandler)
		r.Put("/api/task", updateTaskHandler)
		r.Post("/api/task/done", doneTaskHandler)
	})
}
