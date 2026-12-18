package main

import (
	"encoding/json"
	"log"
	"net/http"
)

/*
-- +goose Up
CREATE TABLE kanji (id UUID PRIMARY KEY, kanji TEXT NOT NULL UNIQUE, onyomi_reading TEXT NOT NULL, kunyomi_reading TEXT NOT NULL, date_added TIMESTAMP NOT NULL, date_modified TIMESTAMP NOT NULL);
*/

func (cfg *apiConfig) getKanji(w http.ResponseWriter, r *http.Request) {

	urlQuery := r.URL.Query()
	urlPath := urlQuery.Get("kanji")

	kanji, err := cfg.db.SingleKanji(r.Context(), urlPath)
	if err != nil {
		http.Error(w, "invalid kanji", http.StatusNotFound)
		return
	}
	singleKanji := Kanji{Id: kanji.ID, Kanji: kanji.Kanji, OnyomiReading: kanji.OnyomiReading, KunyomiReading: kanji.KunyomiReading, DateAdded: kanji.DateAdded, DateModified: kanji.DateModified}

	data, err := json.Marshal(singleKanji)
	if err != nil {
		log.Printf("marshal failed %v", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)
}
