-- name: CreateVocabularyWord :one
INSERT INTO vocabulary (id, word, kana_reading, english_reading, date_added, date_modified)
VALUES (GEN_RANDOM_UUID(), $1, $2, $3, NOW(), NOW())
RETURNING *; 


