package api

import (
	"net/http"

	"go_final_project/pkg/db"
)

// deleteTaskHandler handles the /delete endpoint, which deletes a task based on the provided ID.
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {

	id := r.FormValue("id")
	if id == "" {
		writeJSON(w, map[string]string{
			"error": "не указан идентификатор",
		})
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, map[string]string{})
}
