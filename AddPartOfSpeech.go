package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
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
}
