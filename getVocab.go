package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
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

func getVocab(w http.ResponseWriter, r *http.Request) {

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
}
