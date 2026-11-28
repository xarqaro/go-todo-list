package api

import (
	"github.com/go-chi/chi/v5"
)

func Init(r chi.Router) {
	r.Get("/api/nextdate", nextDateHandler)
	r.Get("/api/tasks", tasksHandler)
	r.Get("/api/task", getTaskHandler)
	r.Post("/api/task", addTaskHandler)
	r.Delete("/api/task", deleteTaskHandler)
	r.Put("/api/task", updateTaskHandler)
	r.Post("/api/task/done", doneTaskHandler)
	r.Post("/api/signin", signInHandler)
}
