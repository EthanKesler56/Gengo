package main

import (
	"encoding/json"
	"log"
	"net/http"
)

//Right now, words are only "queryable" from the 'word' (Japanese) column. Add at a later point in time add more, also only returns one word each query.

func (cfg *apiConfig) getSingleVocab(w http.ResponseWriter, r *http.Request) {

	urlQuery := r.URL.Query()
	urlPath := urlQuery.Get("word")

	singleVocab, err := cfg.db.SingleVocab(r.Context(), urlPath)

	if err != nil {
		http.Error(w, "invalid word", http.StatusNotFound)
		return
	}
	vocab := VocabularyWord{ID: singleVocab.ID, Word: singleVocab.Word, KanaReading: singleVocab.KanaReading, EnglishMeaning: singleVocab.EnglishMeaning, DateAdded: singleVocab.DateAdded, DateModified: singleVocab.DateModified}

	data, err := json.Marshal(vocab)
	if err != nil {
		log.Printf("marshal failed %v", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)

}
