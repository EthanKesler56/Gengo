 --name: GetAllVocabWords :many
 SELECT * FROM vocabulary
 ORDER BY date_added ASC; 