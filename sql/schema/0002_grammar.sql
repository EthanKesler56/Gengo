-- +goose Up 
CREATE TABLE grammar (ID UUID PRIMARY KEY,
grammatical_structure TEXT UNIQUE NOT NULL, 
english_meaning TEXT NOT NULL, 
date_added TIMESTAMP NOT NULL,
date_modified TIMESTAMP NOT NULL); 


CREATE TABLE verb_conjugation (id UUID PRIMARY KEY, 
dictionary_form TEXT, ます_form TEXT, 
て_form TEXT, negative_form TEXT, potential_form TEXT, 
volitional_form TEXT, causative_form TEXT, passive_form TEXT, 
causative_passive_form TEXT, date_added TIMESTAMP, date_modified TIMESTAMP);



-- +goose Down
DROP TABLE grammar CASCADE; 
DROP TABLE verb_conjugation; 