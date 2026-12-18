-- name: SingleVocab :one
SELECT * FROM vocabulary
WHERE word = $1;    


-- name: SingleGrammarStruct :one
SELECT * FROM grammar 
WHERE grammatical_structure = $1; 


-- name: SingleKanji :one
SELECT * FROM kanji 
WHERE kanji = $1;  