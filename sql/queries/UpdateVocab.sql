-- name: UpdateVocab :one 
UPDATE vocabulary SET word = $1, date_modified = NOW()
WHERE english_meaning = $2
RETURNING *; 