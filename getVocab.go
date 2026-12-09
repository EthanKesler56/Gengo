/*
This is probably going to need to be modified in the future as returning all vocabulary words can yield
thousands, which is likely going to cause some sort of problem...
*/

package main

import (
	"encoding/json"
	"log"
	"net/http"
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
