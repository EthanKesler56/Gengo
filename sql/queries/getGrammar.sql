-- name: SingleGrammarStruct :one
SELECT * FROM grammar 
WHERE grammatical_structure = $1; 


-- name: SingleVerbConj :one 
SELECT * FROM verb_conjugation
WHERE dictionary_form = $1; 