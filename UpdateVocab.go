package main

import (
	"encoding/json"
	"log"
	"net/http"

	"main.go/internal/database"
)

func (cfg *apiConfig) updateVocab(w http.ResponseWriter, r *http.Request) {
	type returnvals struct {
		Error string `json:"error"`
	}
	vals := returnvals{Error: "Something went wrong"}
	decoder := json.NewDecoder(r.Body)
	params := VocabularyWord{}
	err := decoder.Decode(&params)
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
	updateVocabParams := database.UpdateVocabParams{Word: params.Word, KanaReading: params.KanaReading}
	dbupdateVocab, err := cfg.db.UpdateVocab(r.Context(), updateVocabParams)
	if err != nil {
		log.Printf("Error with vocab params: %v", err)
		w.WriteHeader(500)
		return
	}
	resp := VocabularyWord{Word: dbupdateVocab.Word, KanaReading: dbupdateVocab.KanaReading}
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
