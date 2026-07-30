package api

import "net/http"

const dateFormat = "20060102"

// appPassword holds the value of TODO_PASSWORD, read once at startup in Init
// and reused by auth() and signinHandler on every request instead of calling
// os.Getenv repeatedly.
var appPassword string

// Init registers the API routes. password is the value of TODO_PASSWORD read
// once by the caller at startup; an empty string disables authentication.
func Init(password string) {
	appPassword = password

	http.HandleFunc("/api/signin", signinHandler)

	http.HandleFunc("/api/nextdate", nextDateHandler)
	http.HandleFunc("/api/task", auth(taskHandler))
	http.HandleFunc("/api/tasks", auth(tasksHandler))
	http.HandleFunc("/api/task/done", auth(doneTaskHandler))
}