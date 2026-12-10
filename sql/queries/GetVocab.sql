-- name: GetVocab :many
SELECT * FROM vocabulary
ORDER BY date_added ASC; 



-- name: GetSingleVocabFromEnglish :one
SELECT id, word,kana_reading,english_reading  FROM vocabulary 
WHERE ID = $1;  