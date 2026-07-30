package api

import (
	"net/http"

	"go_final_project/pkg/db"
)

// defaultTasksLimit is the maximum number of tasks returned by /api/tasks in one response.
const defaultTasksLimit = 50

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// tasksHandler handles the /tasks endpoint, which retrieves a list of tasks based on the provided search criteria.
func tasksHandler(w http.ResponseWriter, r *http.Request) {

	search := r.FormValue("search")

	tasks, err := db.Tasks(search, defaultTasksLimit)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, TasksResp{
		Tasks: tasks,
	})
}