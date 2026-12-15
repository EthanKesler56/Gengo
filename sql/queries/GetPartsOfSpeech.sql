-- name: GetVocabFromPartOfSpeech :many
SELECT * FROM vocabulary
WHERE part_of_speech = $1; 