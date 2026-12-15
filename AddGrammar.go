package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"main.go/internal/database"
)

/*
CREATE TABLE grammar (ID UUID PRIMARY KEY,
grammatical_structure TEXT UNIQUE NOT NULL,
english_meaning TEXT NOT NULL,
date_added TIMESTAMP NOT NULL,
date_modified TIMESTAMP NOT NULL);
*/

type GrammarStructure struct {
	ID             uuid.UUID `json:"id"`
	GrammarStruct  string    `json:"grammatical_structure"`
	Englishmeaning string    `json:"english_meaning"`
	DateAdded      time.Time `json:"date_added"`
	DateModified   time.Time `json:"date_modified"`
}

func (cfg *apiConfig) AddGrammar(w http.ResponseWriter, r *http.Request) {
	type returnvals struct {
		Error string `json:"error"`
	}
	decoder := json.NewDecoder(r.Body)
	params := GrammarStructure{}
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
	gramarParams := database.AddGrammaticalStructureParams{GrammaticalStructure: params.GrammarStruct, EnglishMeaning: params.Englishmeaning}
	dbGrammar, err := cfg.db.AddGrammaticalStructure(r.Context(), gramarParams)
	if err != nil {
		log.Printf("Error with grammar params: %v", err)
		w.WriteHeader(500)
	}
	resp := GrammarStructure{ID: dbGrammar.ID, GrammarStruct: dbGrammar.GrammaticalStructure, Englishmeaning: dbGrammar.EnglishMeaning, DateAdded: dbGrammar.DateAdded, DateModified: dbGrammar.DateModified}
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
