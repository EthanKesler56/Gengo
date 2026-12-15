-- +goose Up 
ALTER TABLE vocabulary 
ADD COLUMN part_of_speech TEXT; 