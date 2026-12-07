package main

import (
	"net/http"

	_ "github.com/lib/pq"
	"main.go/internal/database"
)

// Struct to hold stateful in-memory data that needs to be tracked.
type apiConfig struct {
	db *database.Queries
}

func main() {

	/*
		dbURL := os.Getenv("DB_URL")
		db, err := sql.Open("postgres", dbURL)
		if err != nil {
			log.Fatal("Couldn't connect to database", err)
		}
		dbQueries := database.New(db)
	*/
	const port = "8080"

	//Handles incoming requests
	mux := http.NewServeMux()
	//Health Check to see if server is ready to receive traffic.
	mux.HandleFunc("GET /api/health", handlerReadiness)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
	srv.ListenAndServe()
}
