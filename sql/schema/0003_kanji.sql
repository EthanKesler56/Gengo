-- +goose Up 
CREATE TABLE kanji (id UUID PRIMARY KEY, kanji TEXT NOT NULL UNIQUE, onyomi_reading TEXT NOT NULL, kunyomi_reading TEXT NOT NULL, date_added TIMESTAMP NOT NULL, date_modified TIMESTAMP NOT NULL); 



-- +goose Down 
DROP TABLE kanji; 