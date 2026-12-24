package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"main.go/internal/database"
)

// Struct to hold stateful in-memory data that needs to be tracked.
type apiConfig struct {
	db *database.Queries
}

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Couldn't connect to database", err)
	}
	dbQueries := database.New(db)

	const port = "8080"
	apiCfg := apiConfig{db: dbQueries}

	//Handles incoming requests
	mux := http.NewServeMux()
	//Health Check to see if server is ready to receive traffic.
	mux.HandleFunc("GET /api/healthz", apiCfg.handlerReadiness)
	mux.HandleFunc("GET /api/vocab", apiCfg.getSingleVocab)
	mux.HandleFunc("GET /api/kanji", apiCfg.getKanji)
	//mux.HandleFunc("GET /api/GetAllVocab", apiCfg.GetAllPartsOfSpeech)
	mux.HandleFunc("PUT /api/updatevocab", apiCfg.updateVocab)
	mux.HandleFunc("POST /api/partofspeech", apiCfg.AddPartOfSpeech)
	mux.HandleFunc("POST  /api/vocab", apiCfg.AddVocabulary)
	mux.HandleFunc("POST /api/grammar", apiCfg.AddGrammar)
	mux.HandleFunc("POST /api/verb_conjugation", apiCfg.AddVerbConjugation)
	mux.HandleFunc("POST /api/kanji", apiCfg.AddKanji)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
	srv.ListenAndServe()
}
