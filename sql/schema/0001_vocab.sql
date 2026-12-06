-- +goose Up 
CREATE TABLE vocabulary(id TEXT primary key, word TEXT NOT NULL UNIQUE, kana_reading TEXT, english_reading TEXT, date_added TIMESTAMP, date_modified TIMESTAMP);



-- +goose Down
DROP TABLE vocabulary; 