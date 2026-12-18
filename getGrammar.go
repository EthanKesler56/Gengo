package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func (cfg *apiConfig) singleGrammarStruct(w http.ResponseWriter, r *http.Request) {

	urlQuery := r.URL.Query()
	urlPath := urlQuery.Get("grammar_structure")

	singleGrammar, err := cfg.db.SingleGrammarStruct(r.Context(), urlPath)
	if err != nil {
		http.Error(w, "invalid grammar structure", http.StatusNotFound)
		return
	}
	gramStruct := GrammarStructure{ID: singleGrammar.ID, GrammarStruct: singleGrammar.GrammaticalStructure, Englishmeaning: singleGrammar.EnglishMeaning, DateAdded: singleGrammar.DateAdded, DateModified: singleGrammar.DateModified}
	data, err := json.Marshal(gramStruct)
	if err != nil {
		log.Printf("marshal failed %v", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)
}

func (cfg *apiConfig) SingleVerbConj(w http.ResponseWriter, r *http.Request) {
	urlQuery := r.URL.Query()
	urlPath := urlQuery.Get("verb_conjugation")

	singleVerbConj, err := cfg.db.SingleVerbConj(r.Context(), urlPath)
	if err != nil {
		http.Error(w, "invalid verb conjugation", http.StatusNotFound)
		return
	}
	verbConj := VerbConjugation{ID: singleVerbConj.ID, DictionaryForm: singleVerbConj.DictionaryForm,
		Politeform: singleVerbConj.PoliteForm, TeForm: singleVerbConj.TeForm, NegativeForm: singleVerbConj.NegativeForm,
		PotentialForm: singleVerbConj.PotentialForm, VolitionalForm: singleVerbConj.VolitionalForm, CausativeForm: singleVerbConj.CausativeForm,
		CausativePassiveForm: singleVerbConj.CausativePassiveForm, DateAdded: singleVerbConj.DateAdded, DateModified: singleVerbConj.DateModified}

	data, err := json.Marshal(verbConj)
	if err != nil {
		log.Printf("marshal failed %v", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)
}
