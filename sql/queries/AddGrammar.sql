-- name: AddGrammaticalStructure :one
INSERT INTO grammar (id, grammatical_structure, english_meaning, date_added, date_modified)
VALUES (gen_random_uuid(), $1, $2, NOW(), NOW())
RETURNING *; 






