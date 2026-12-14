package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"main.go/internal/database"
)

// Creating Part of Speech struct
type PartOfSpeech struct {
	ID           uuid.UUID `json:"id"`
	PartOfSpeech string    `json:"part_of_speech"`
	DateAdded    time.Time `json:"date_added"`
	DateModified time.Time `json:"date_modified"`
}

func (cfg *apiConfig) AddPartOfSpeech(w http.ResponseWriter, r *http.Request) {

	type returnvals struct {
		Error string `json:"error"`
	}
	decoder := json.NewDecoder(r.Body)
	params := PartOfSpeech{}
	err := decoder.Decode(&params)
	vals := returnvals{Error: "Something went wrong"}
	if err != nil {
		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(400)
		data, err := json.Marshal(vals)
		if err != nil {
			log.Fatal(err)
		}
		w.Write(data)
		return
	}
	speechParams := database.PartOfSpeech{PartOfSpeech: params.PartOfSpeech}
	dbSpeech, err := cfg.db.CreatePartOfSpeech(r.Context(), speechParams.PartOfSpeech)
	if err != nil {
		log.Printf("Error with speech params %v", err)
		w.WriteHeader(500)
		return
	}
	resp := PartOfSpeech{ID: dbSpeech.ID, PartOfSpeech: dbSpeech.PartOfSpeech, DateAdded: dbSpeech.DateAdded, DateModified: dbSpeech.DateModified}
	data, err := json.Marshal(resp)
	if err != nil {
		log.Printf("marshal failed: %v", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	w.Write(data)

}
