package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"main.go/internal/database"
)

// structs whose fields will map to the received JSON data for manipulation or vise versa
type vocabWord struct {
	ID             uuid.UUID `json:"id"`
	Word           string    `json:"word"`
	KanaReading    string    `json:"kana_reading"`
	EnglishReading string    `json:"english_reading"`
	DateAdded      time.Time `json:"date_added"`
	DateModified   time.Time `json:"date_modified"`
}

type returnvals struct {
	Error string `json:"error"`
}

// add vocab becomes a method on the apiConfig struct (which is used to store in memory data that needs to be tracked)
func (cfg *apiConfig) addVocab(w http.ResponseWriter, r *http.Request) {

	// Decoding section to turn the JSON data received in a request and turn it into usable Go code

	decoder := json.NewDecoder(r.Body)
	params := vocabWord{}
	vals := returnvals{}
	err := decoder.Decode(&params)
	if err != nil {
		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(400)
		//marshalling is encoding given data into JSON.
		data, err := json.Marshal(vals)
		if err != nil {
			log.Print(err)
		}
		w.Write(data)
		return
	}
	log.Printf("HERE %q", params.KanaReading)
	vocabParams := database.CreateVocabularyWordParams{Word: params.Word, KanaReading: sql.NullString{String: params.KanaReading, Valid: true}, EnglishReading: sql.NullString{String: params.EnglishReading, Valid: true}}
	dbVocab, err := cfg.db.CreateVocabularyWord(r.Context(), vocabParams)
	if err != nil {
		log.Printf("HERE Error adding vocabulary word %v", err)
		w.WriteHeader(500)
		return
	}
	resp := vocabWord{ID: dbVocab.ID, Word: dbVocab.Word, KanaReading: dbVocab.KanaReading.String, EnglishReading: dbVocab.EnglishReading.String, DateAdded: dbVocab.DateAdded.Time, DateModified: dbVocab.DateModified.Time}
	data, err := json.Marshal(resp)
	if err != nil {
		log.Printf("Error marshalling data %T", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	w.Write(data)
	fmt.Println(string(data))
}
