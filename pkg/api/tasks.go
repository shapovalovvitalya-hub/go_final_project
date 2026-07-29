package api

import (
	"net/http"

	"go_final_project/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// tasksHandler handles the /tasks endpoint, which retrieves a list of tasks based on the provided search criteria.
func tasksHandler(w http.ResponseWriter, r *http.Request) {

	search := r.FormValue("search")

	tasks, err := db.Tasks(search, 50)

	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, TasksResp{
		Tasks: tasks,
	})
}
