-- name: AddVocabularyWord :one
INSERT INTO vocabulary (id, word, kana_reading, english_meaning, part_of_speech_id, date_added, date_modified)
VALUES (gen_random_uuid(), $1, $2, $3,$4, NOW(), NOW())
RETURNING *; 