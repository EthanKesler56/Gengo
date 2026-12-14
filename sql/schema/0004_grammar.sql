-- +goose Up
CREATE TABLE grammar (id UUID PRIMARY KEY,
grammar_structure TEXT UNIQUE NOT NULL, 
english_meaning TEXT, 
date_added TIMESTAMP, 
date_modified TIMESTAMP);

CREATE TABLE verb_conjugation (id UUID PRIMARY KEY, 
dictionary_form TEXT, ます_form TEXT, 
て_form TEXT, negative_form TEXT, potential_form TEXT, 
volitional_form TEXT, causative_form TEXT, passive_form TEXT, 
causative_passive_form TEXT, date_added TIMESTAMP, date_modified TIMESTAMP);
--Add a way to reference a random verb here

-- +goose Down
DROP TABLE grammar; 
DROP TABLE verb_conjugation; 