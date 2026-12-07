-- +goose Up 
CREATE TABLE grammar (id UUID PRIMARY KEY, Grammatical_Structure TEXT NOT NULL UNIQUE, date_added TIMESTAMP, date_modified TIMESTAMP);


-- +goose Down
DROP TABLE grammar; 