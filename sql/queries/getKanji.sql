-- name: SingleKanji :one
SELECT * FROM kanji 
WHERE kanji = $1;    