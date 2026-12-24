-- name: UpdateVocab :one 
UPDATE vocabulary SET kana_reading = $1, date_modified = NOW()
WHERE word = $2
RETURNING *; 