-- name: CreateVocabularyWord :one
INSERT INTO vocabulary (id, word, kana_reading, english_reading, part_of_speech_id, date_added, date_modified)
VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
RETURNING *; 


