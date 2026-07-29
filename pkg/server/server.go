package server

import (
	"log"
	"net/http"
	"os"

	"go_final_project/pkg/api"
	"go_final_project/pkg/db"
)

func Start() {

	dbFile := "scheduler.db"

	// Starred Task: TODO_DBFILE Support
	if env := os.Getenv("TODO_DBFILE"); env != "" {
		dbFile = env
	}

	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}

	// Initialize the API routes
	api.Init()

	// Serve static files from the web directory
	webDir := "./web"

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	//Starred Task: TODO_PORT Support
	port := os.Getenv("TODO_PORT")

	if port == "" {
		port = "7540"
	}

	log.Printf("Server started on :%s", port)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}
