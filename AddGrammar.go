package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"main.go/internal/database"
)

type VerbConjugation struct {
	ID                   uuid.UUID `json:"id"`
	DictionaryForm       string    `json:"dictionary_form"`
	Politeform           string    `json:"polite_form"`
	TeForm               string    `json:"te_form"`
	NegativeForm         string    `json:"negative_form"`
	PotentialForm        string    `json:"potential_form"`
	VolitionalForm       string    `json:"volitional_form"`
	CausativeForm        string    `json:"causative_form"`
	PassiveForm          string    `json:"passive_form"`
	CausativePassiveForm string    `json:"causative_passive_form"`
	DateAdded            time.Time `json:"date_added"`
	DateModified         time.Time `json:"date_modified"`
}

type GrammarStructure struct {
	ID             uuid.UUID `json:"id"`
	GrammarStruct  string    `json:"grammatical_structure"`
	Englishmeaning string    `json:"english_meaning"`
	DateAdded      time.Time `json:"date_added"`
	DateModified   time.Time `json:"date_modified"`
}

func (cfg *apiConfig) AddGrammar(w http.ResponseWriter, r *http.Request) {
	type returnvals struct {
		Error string `json:"error"`
	}
	decoder := json.NewDecoder(r.Body)
	params := GrammarStructure{}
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
	gramarParams := database.AddGrammaticalStructureParams{GrammaticalStructure: params.GrammarStruct, EnglishMeaning: params.Englishmeaning}
	dbGrammar, err := cfg.db.AddGrammaticalStructure(r.Context(), gramarParams)
	if err != nil {
		log.Printf("Error with grammar params: %v", err)
		w.WriteHeader(500)
		return
	}
	resp := GrammarStructure{ID: dbGrammar.ID, GrammarStruct: dbGrammar.GrammaticalStructure, Englishmeaning: dbGrammar.EnglishMeaning, DateAdded: dbGrammar.DateAdded, DateModified: dbGrammar.DateModified}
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

func (cfg *apiConfig) AddVerbConjugation(w http.ResponseWriter, r *http.Request) {
	type returnvals struct {
		Error string `json:"error"`
	}
	decoder := json.NewDecoder(r.Body)
	params := VerbConjugation{}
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

	verbConjParams := database.AddVerbConjugationParams{DictionaryForm: params.DictionaryForm, PoliteForm: params.Politeform, TeForm: params.TeForm, NegativeForm: params.NegativeForm,
		PotentialForm: params.PotentialForm, VolitionalForm: params.VolitionalForm, CausativeForm: params.CausativeForm, PassiveForm: params.VolitionalForm, CausativePassiveForm: params.CausativePassiveForm}

	dbVerbConj, err := cfg.db.AddVerbConjugation(r.Context(), verbConjParams)
	if err != nil {
		log.Printf("Error with verb conjugation params: %v", err)
		w.WriteHeader(500)
	}
	resp := VerbConjugation{ID: dbVerbConj.ID, DictionaryForm: dbVerbConj.DictionaryForm, Politeform: dbVerbConj.PoliteForm, TeForm: dbVerbConj.TeForm, NegativeForm: dbVerbConj.NegativeForm, PotentialForm: dbVerbConj.PotentialForm,
		VolitionalForm: dbVerbConj.VolitionalForm, CausativeForm: dbVerbConj.CausativeForm, PassiveForm: dbVerbConj.PassiveForm, CausativePassiveForm: dbVerbConj.CausativePassiveForm}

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
