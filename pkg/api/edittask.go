package api

import (
	"encoding/json"
	"net/http"

	"go_final_project/pkg/db"
)

// getTaskHandler handles the /gettask endpoint, which retrieves a task based on the provided ID.
func getTaskHandler(w http.ResponseWriter, r *http.Request) {

	id := r.FormValue("id")

	if id == "" {
		writeJSON(w, map[string]string{
			"error": "не указан идентификатор",
		})
		return
	}

	task, err := db.GetTask(id)

	if err != nil {
		writeJSON(w, map[string]string{
			"error": "задача не найдена",
		})
		return
	}

	writeJSON(w, task)
}

// updateTaskHandler handles the /updatetask endpoint, which updates an existing task based on the provided data.
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {

	var task db.Task

	err := json.NewDecoder(r.Body).Decode(&task)

	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	if task.ID == "" {
		writeJSON(w, map[string]string{
			"error": "не указан идентификатор",
		})
		return
	}

	if task.Title == "" {
		writeJSON(w, map[string]string{
			"error": "не указан заголовок задачи",
		})
		return
	}

	err = checkDate(&task)

	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	err = db.UpdateTask(&task)

	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, map[string]string{})
}
