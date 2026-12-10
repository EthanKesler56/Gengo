-- name: GetVocab :many
SELECT * FROM vocabulary
ORDER BY date_added ASC; 



-- name: GetSingleVocabFromID :one
SELECT id, word,kana_reading,english_reading  FROM vocabulary 
WHERE ID = $1;  


-- name: GetSingleVocabFromEnglish :one
SELECT word,kana_reading FROM vocabulary
WHERE english_reading = $1;