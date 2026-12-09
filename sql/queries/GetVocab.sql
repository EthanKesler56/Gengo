-- name: GetVocab :many
SELECT * FROM vocabulary
ORDER BY date_added ASC; 



-- name: GetSingleVocabFromEnglish :one
SELECT * FROM vocabulary 
WHERE english_reading = $1;  