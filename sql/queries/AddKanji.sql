-- name: AddKanji :one
INSERT INTO kanji (id, kanji, onyomi_reading, kunyomi_reading, date_added, date_modified)
VALUES (gen_random_uuid(), $1, $2, $3, NOW(), NOW())
RETURNING *;  