package api

import (
	"encoding/json"
	"go1f/pkg/db"
	"net/http"
)

type ErrorResponse struct {
	Error string `json:"error"`
}
type IDResponse struct {
	ID string `json:"id"`
}
type TokenResponse struct {
	Token string `json:"token"`
}
type TasksResponse struct {
	Tasks []*db.Task `json:"tasks"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")

	res, err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)
	w.Write(res)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, ErrorResponse{
		Error: err.Error(),
	})
}
