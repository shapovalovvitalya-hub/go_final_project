package server

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go_final_project/pkg/api"
	"go_final_project/pkg/db"
)

// shutdownTimeout is how long Start waits for in-flight requests to finish
// before forcibly closing the server on shutdown.
const shutdownTimeout = 5 * time.Second

func Start() {

	dbFile := "scheduler.db"

	// Starred Task: TODO_DBFILE Support
	if env := os.Getenv("TODO_DBFILE"); env != "" {
		dbFile = env
	}

	if err := db.Init(dbFile); err != nil {
    log.Printf("database initialization failed: %v", err)
    return
	}

	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("error closing database connection: %v", err)
		}
	}()

	// Read configuration once at startup instead of on every request.
	password := os.Getenv("TODO_PASSWORD")

	// Initialize the API routes
	api.Init(password)

	// Serve static files from the web directory
	webDir := "./web"

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	//Starred Task: TODO_PORT Support
	port := os.Getenv("TODO_PORT")

	if port == "" {
		port = "7540"
	}

	srv := &http.Server{
		Addr: ":" + port,
	}

	// Run the server in a separate goroutine so we can listen for shutdown
	// signals and stop gracefully instead of exiting via log.Fatal.
	serverErr := make(chan error, 1)

	go func() {
		log.Printf("Server started on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErr <- err
			return
		}
		serverErr <- nil
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	select {
	case err := <-serverErr:
		if err != nil {
			log.Printf("server error: %v", err)
		}
	case <-stop:
		log.Println("shutdown signal received")

		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("error during server shutdown: %v", err)
		}

		<-serverErr
	}
}