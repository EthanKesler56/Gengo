-- name: CreatePartOfSpeech :one
INSERT INTO part_of_speech (id, part_of_speech, date_added, date_modified) 
VALUES (gen_random_uuid(), $1, NOW(), NOW())
RETURNING *; 