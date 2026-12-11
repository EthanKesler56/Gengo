/*
This is probably going to need to be modified in the future as returning all vocabulary words can yield
thousands, which is likely going to cause some sort of problem...
*/

package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
)

// getVocab is a method on the apiConfig struct (which is used to store in memory data that needs to be tracked)

func (cfg *apiConfig) getVocab(w http.ResponseWriter, r *http.Request) {
	//declare a variable that is an empty slice containing the response type, which in this case is the 'vocabWord' struct.
	allVocab := []vocabWord{}

	/*
	   Run sqlc after writing sql logic -> sqlc generates go code to use to retrieve data to pass back and forth to a sql database.
	   by calling the generated sql method is what allows you to manipulate sql data. such as what is below.
	*/
	dbAllVocab, err := cfg.db.GetVocab(r.Context())
	if err != nil {
		log.Printf("Error retrieving vocabulary word: %v", err)
		w.WriteHeader(500)
		return
	}

	//to iterate over elements in a slice...: for INDEX,ELEMENT := range SLICE
	//dbAllVocab returns a slice of type 'Vocabulary'
	for _, element := range dbAllVocab {
		allVocab = append(allVocab, vocabWord{ID: element.ID, Word: element.Word, KanaReading: element.KanaReading.String, DateAdded: element.DateAdded.Time, DateModified: element.DateModified.Time})

	}
	//Marshalling to turn 'AllVocab' (which is a slice containing the queried SQL data) into JSON to send back to the client as a response to it's request.
	data, err := json.Marshal(allVocab)
	if err != nil {
		log.Printf("Error retrieving vocab: %v", err)
		w.WriteHeader(500)
		return
	}
	//Response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)

}

func (cfg *apiConfig) getSingleVocabFromID(w http.ResponseWriter, r *http.Request) {

	// Response structs like the one below need to be created so that you can declare what you want to be returned.
	type IDResponse struct {
		Word           string `json:"word"`
		KanaReading    string `json:"kana_reading"`
		EnglishReading string `json:"english_reading"`
	}

	//What I want to return: {ID, word, kana_reading, english_reading}
	urlPath := r.PathValue("ID")
	parseUuid, err := uuid.Parse(urlPath)
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	//make the call to turn SQL code into Go code and vice versa.
	uuidVocab, err := cfg.db.GetSingleVocabFromID(r.Context(), parseUuid)
	if err != nil {
		log.Printf("error occurred %v", err)
		http.Error(w, "invalid UUID", http.StatusNotFound)
		return
	}
	resp := IDResponse{Word: uuidVocab.Word, KanaReading: uuidVocab.KanaReading.String, EnglishReading: uuidVocab.EnglishReading.String}
	data, err := json.Marshal(resp)
	if err != nil {
		log.Printf("Marshal Failed: %v", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)

}

func (cfg *apiConfig) getSingleVocabFromEnglish(w http.ResponseWriter, r *http.Request) {
	type EnglishResponse struct {
		Word        string `json:"word"`
		KanaReading string `json:"kana_reading"`
	}
	//urlPath := r.PathValue("word")
	//query := r.URL.Query()
	//word := query.Get("english")

	//	if word == "" {
	//		http.Error(w, "missing word parameter", http.StatusBadRequest)
	//		return
	//	}

	//format to strip whitespace, turn to lowercase, etc., etc. but for the sake of learning leaving it unchanged right now to see what happens.
	englishString := sql.NullString{String: word, Valid: true}
	englishWord, err := cfg.db.GetSingleVocabFromEnglish(r.Context(), englishString)
	if err != nil {
		log.Printf("error occurred %v", err)
		http.Error(w, "invalid word", http.StatusNotFound)
		return
	}

	resp := EnglishResponse{Word: englishWord.Word, KanaReading: englishWord.KanaReading.String}

	data, err := json.Marshal(resp)
	if err != nil {
		log.Printf("Marshal Failed: %v", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)

}
