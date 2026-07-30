package api

import (
	"errors"
	"net/http"
	"time"

	"go_final_project/pkg/db"
)

// doneTaskHandler handles the /done endpoint, which marks a task as done based on the provided ID.
	func doneTaskHandler(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		id := r.FormValue("id")
		if id == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "не указан идентификатор",
			})
			return
		}

		task, err := db.GetTask(id)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, db.ErrTaskNotFound) {
				status = http.StatusNotFound
			}
			writeJSON(w, status, map[string]string{
				"error": err.Error(),
			})
			return
		}

		// Non-periodic task
		if task.Repeat == "" {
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
			return
		}

		// Periodic task
		next, err := NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
			return
		}

		if err := db.UpdateDate(next, id); err != nil {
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