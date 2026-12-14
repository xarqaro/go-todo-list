package api

import (
	"go1f/pkg/db"
	"net/http"
	"time"
)

func (s *Server) listTasks(w http.ResponseWriter, r *http.Request) {
	var tasks []*db.Task
	var err error

	search := r.URL.Query().Get("search")

	if search == "" {
		tasks, err = s.store.Tasks(r.Context(), 50)
		if err != nil {
			return
		}
	} else if t, err := time.Parse("02.01.2006", search); err == nil {
		formattedDate := t.Format(dateFormat)

		tasks, err = s.store.TasksByDate(r.Context(), formattedDate, 50)
		if err != nil {
			return
		}
	} else {
		tasks, err = s.store.TasksBySearch(r.Context(), search, 50)
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, TasksResponse{
		Tasks: tasks,
	})
}
