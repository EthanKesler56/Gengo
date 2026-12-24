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
	decoder := json.NewDecoder(r.Body)
	params := VocabularyWord{}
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

	updateVocab := database.UpdateVocabParams{Word: params.Word, EnglishMeaning: params.EnglishMeaning}

	dbUpdate, err := cfg.db.UpdateVocab(r.Context(), updateVocab)
	if err != nil {
		log.Printf("Error updating vocab %v", err)
		w.WriteHeader(500)
		return
	}

	resp := VocabularyWord{ID: dbUpdate.ID, Word: dbUpdate.Word, KanaReading: dbUpdate.KanaReading, EnglishMeaning: dbUpdate.EnglishMeaning, DateAdded: dbUpdate.DateAdded, DateModified: dbUpdate.DateModified}
	data, err := json.Marshal(resp)

	if err != nil {
		log.Printf("marshal failed %v", err)
		w.WriteHeader(500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)

}
