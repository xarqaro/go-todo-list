package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"go1f/pkg/db"
)

func today() time.Time {
	t := time.Now()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func checkDate(task *db.Task) error {
	var next string
	now := today()

	if task.Date == "" {
		task.Date = now.Format(dateFormat)
	}

	t, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return err
	}

	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
		if t.Before(now) {
			task.Date = next
		}
	}

	if t.Before(now) {
		if task.Repeat == "" {
			task.Date = now.Format(dateFormat)
		}
	}

	return nil
}

func createTask(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if task.Title == "" {
		writeError(w, http.StatusBadRequest, errors.New("title field is empty"))
		return
	}

	err = checkDate(&task)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	id, err := db.AddTask(r.Context(), &task)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, IDResponse{
		ID: strconv.FormatInt(id, 10),
	})
}

func getTaskId(r *http.Request) (string, error) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		return "", errors.New("id query parameter is required")
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return "", err
	}
	if id <= 0 {
		return "", errors.New("id must be a positive integer")
	}

	return idStr, nil
}

func getTask(w http.ResponseWriter, r *http.Request) {
	id, err := getTaskId(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	task, err := db.GetTask(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func deleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := getTaskId(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	err = db.DeleteTask(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNoContent, err)
		return
	}

	writeJSON(w, http.StatusNoContent, struct{}{})
}

func updateTask(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := checkDate(&task); err != nil {
		writeError(w, http.StatusOK, err)
		return
	}

	err := db.UpdateTask(r.Context(), &task)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, struct{}{})
}

func completeTask(w http.ResponseWriter, r *http.Request) {
	id, err := getTaskId(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	task, err := db.GetTask(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if task.Repeat == "" {
		err := db.DeleteTask(r.Context(), id)
		if err != nil {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeJSON(w, http.StatusOK, struct{}{})
		return
	}

	nextDate, err := NextDate(today(), task.Date, task.Repeat)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err := db.UpdateDate(r.Context(), task.ID, nextDate); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}

	writeJSON(w, http.StatusOK, struct{}{})
}
