-- +goose Up 
CREATE TABLE kanji(id UUID PRIMARY KEY, kanji TEXT NOT NULL UNIQUE, on_yomi TEXT, kun_yomi TEXT);


-- +goose Down
DROP TABLE kanji; 