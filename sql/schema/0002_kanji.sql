-- +goose Up 
CREATE TABLE kanji (id UUID PRIMARY KEY, kanji TEXT NOT NULL, on_yomi_reading TEXT, kun_yomi_reading TEXT, date_added TIMESTAMP, date_modified TIMESTAMP);



-- +goose Down
DROP TABLE kanji;