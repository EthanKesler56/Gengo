package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"main.go/internal/database"
)

type Kanji struct {
	Id             uuid.UUID `json:"id"`
	Kanji          string    `json:"kanji"`
	OnyomiReading  string    `json:"onyomi_reading"`
	KunyomiReading string    `json:"kunyomi_reading"`
	DateAdded      time.Time `json:"date_added"`
	DateModified   time.Time `json:"date_modified"`
}

func (cfg *apiConfig) AddKanji(w http.ResponseWriter, r *http.Request) {

	type returnvals struct {
		Error string `json:"error"`
	}
	decoder := json.NewDecoder(r.Body)
	params := Kanji{}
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
	kanjiParams := database.AddKanjiParams{Kanji: params.Kanji, OnyomiReading: params.OnyomiReading, KunyomiReading: params.KunyomiReading}
	dbKanji, err := cfg.db.AddKanji(r.Context(), kanjiParams)
	if err != nil {
		log.Printf("Error with Kanji: %v", err)
		w.WriteHeader(500)
		return
	}
	resp := Kanji{Id: dbKanji.ID, Kanji: dbKanji.Kanji, OnyomiReading: dbKanji.OnyomiReading, KunyomiReading: dbKanji.KunyomiReading, DateAdded: dbKanji.DateAdded, DateModified: dbKanji.DateModified}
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
