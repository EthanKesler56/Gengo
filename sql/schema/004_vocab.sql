-- +goose Up 
ALTER TABLE vocabulary
DROP COLUMN part_of_speech_id; 