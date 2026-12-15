package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"main.go/internal/database"
)

// Creating VocabularyWord Struct
type VocabularyWord struct {
	ID             uuid.UUID `json:"id"`
	Word           string    `json:"word"`
	KanaReading    string    `json:"kana_reading"`
	EnglishMeaning string    `json:"english_meaning"`
	PartOfSpeech   string    `json:"part_of_speech"`
	PartOfSpeechID uuid.UUID `json:"part_of_speech_id"`
	DateAdded      time.Time `json:"date_added"`
	DateModified   time.Time `json:"date_modified"`
}

func (cfg *apiConfig) AddVocabulary(w http.ResponseWriter, r *http.Request) {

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

	//This vocab is what is being sent in a POST request.
	vocabParams := database.AddVocabularyWordParams{Word: params.Word,
		KanaReading:    params.KanaReading,
		EnglishMeaning: params.EnglishMeaning,
		PartOfSpeech:   params.PartOfSpeech}
	//r.context is 'focused' on the context of the actual request itself. If it gets cancelled or a network issue occurs, context will cancel/stop the request.
	dbVocab, err := cfg.db.AddVocabularyWord(r.Context(), vocabParams)
	if err != nil {
		log.Printf("Error with vocab params: %v", err)
		w.WriteHeader(500)
		return
	}
	resp := VocabularyWord{ID: dbVocab.ID,
		Word:           dbVocab.Word,
		KanaReading:    dbVocab.KanaReading,
		EnglishMeaning: dbVocab.EnglishMeaning,
		PartOfSpeech:   dbVocab.PartOfSpeech,
		//PartOfSpeechID: dbVocab.PartOfSpeechID,
		DateAdded:    dbVocab.DateAdded,
		DateModified: dbVocab.DateModified}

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
