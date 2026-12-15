package main

import (
	"net/http"

	"main.go/internal/database"
)

/*
func (cfg *apiConfig) GetAllPartsOfSpeech(w http.ResponseWriter, r *http.Request) {

	url_path := r.PathValue("part_of_speech")
	newVocab, err := cfg.db.GetVocabFromPartOfSpeech(r.Context(), url_path)
	if err != nil {
		http.Error(w, "Error!", http.StatusNotFound)
		return
	}
	finalVocab := VocabularyWord{ID: newVocab.ID, Word: newVocab.Word, KanaReading: newVocab.KanaReading, EnglishMeaning: newVocab.EnglishMeaning,
		PartOfSpeech: newVocab.PartOfSpeech}

	data, err := json.Marshal(finalVocab)
	if err != nil {
		log.Printf("marshal Failed %v", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)

}

*/

func (cfg *apiConfig) GetAllPartsOfSpeech(w http.ResponseWriter, r *http.Request) {

	url_path := r.PathValue("part_of_speech")
	var err error
	newVocab, err := cfg.db.GetVocabFromPartOfSpeech(r.Context(), url_path)
	if err != nil {
		http.Error(w, "Error!", http.StatusNotFound)
		return
	}
	var dbVocab []database.Vocabulary
	allVocab := []VocabularyWord{}

}

/*

func (cfg *apiConfig) getAllChirps(w http.ResponseWriter, r *http.Request) {
	authorIDStr := r.URL.Query().Get("author_id")
	var author_uuid uuid.UUID
	var err error
	var dbChirps []database.Chirp

	allChirps := []chirp{}
	if authorIDStr != "" {
		author_uuid, err = uuid.Parse(authorIDStr)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Bad Request")
			return
		}
	}
	if author_uuid != uuid.Nil {
		dbChirps, err = cfg.db.GetChirpsByAuthor(r.Context(), author_uuid)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Bad Request")
		}

	} else {
		dbChirps, err = cfg.db.GetAllChirps(r.Context())
	}
	for _, dbChirp := range dbChirps {
		allChirps = append(allChirps, chirp{ID: dbChirp.ID, Created_at: dbChirp.CreatedAt, Updated_at: dbChirp.UpdatedAt,
			Body: dbChirp.Body, User_id: dbChirp.UserID},
		)
	}

	/*
		dbAllChirps, err := cfg.db.GetAllChirps(r.Context())
		if err != nil {
			log.Printf("Error with chirp: %v", err)
			w.WriteHeader(500)
			return
		}
		for _, dbChirp := range dbAllChirps {
			allChirps = append(allChirps, chirp{ID: dbChirp.ID, Created_at: dbChirp.CreatedAt, Updated_at: dbChirp.UpdatedAt,
				Body: dbChirp.Body, User_id: dbChirp.UserID},
			)
		}


	data, err := json.Marshal(allChirps)
	if err != nil {
		log.Printf("Error retreiving chirps: %v", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)

}

*/
