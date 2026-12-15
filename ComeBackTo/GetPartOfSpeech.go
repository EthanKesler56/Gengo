/*
package main

import (
	"encoding/json"
	"log"
	"net/http"

	"main.go/internal/database"
)

type Vocab struct {
	//ID             uuid.UUID `json:"id"`
	Word           string `json:"word"`
	KanaReading    string `json:"kana_reading"`
	EnglishMeaning string `json:"english_meaning"`
	PartOfSpeech   string `json:"part_of_speech"`
	//DateAdded      time.Time `json:"date_added"`
	//DateModified   time.Time `json:"date_modified"`
}

func (cfg *apiConfig) GetAllPartsOfSpeech(w http.ResponseWriter, r *http.Request) {

	var err error
	var dbVocabs []database.Vocabulary
	AllVocab := []Vocab{}
	dbVocabs, err = cfg.db.GetVocabFromPartOfSpeech(r.Context())
	if err != nil {
		log.Printf("Database Error: %v", err)
		http.Error(w, "Issue!", http.StatusInternalServerError)
		return
	}
	for _, dbVocab := range dbVocabs {
		AllVocab = append(AllVocab, Vocab{Word: dbVocab.Word, KanaReading: dbVocab.KanaReading, EnglishMeaning: dbVocab.EnglishMeaning,
			PartOfSpeech: dbVocab.PartOfSpeech})
	}
	data, err := json.Marshal(AllVocab)
	if err != nil {
		http.Error(w, "JSON error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)

}
/*