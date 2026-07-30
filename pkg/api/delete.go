package api

import (
	"errors"
	"net/http"

	"go_final_project/pkg/db"
)

// deleteTaskHandler handles the /delete endpoint, which deletes a task based on the provided ID.
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {

	id := r.FormValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "не указан идентификатор",
		})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, db.ErrTaskNotFound) {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{})
}