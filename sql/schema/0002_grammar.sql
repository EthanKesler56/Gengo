-- +goose Up 
CREATE TABLE grammar (ID UUID PRIMARY KEY,
grammatical_structure TEXT UNIQUE NOT NULL, 
english_meaning TEXT NOT NULL, 
date_added TIMESTAMP NOT NULL,
date_modified TIMESTAMP NOT NULL); 


CREATE TABLE verb_conjugation (id UUID PRIMARY KEY, 
dictionary_form TEXT NOT NULL, polite_form TEXT NOT NULL, 
te_form TEXT NOT NULL, negative_form TEXT NOT NULL, potential_form TEXT NOT NULL, 
volitional_form TEXT NOT NULL, causative_form TEXT NOT NULL, passive_form TEXT NOT NULL, 
causative_passive_form TEXT NOT NULL, date_added TIMESTAMP NOT NULL, date_modified TIMESTAMP NOT NULL);
--add past form, short form


-- +goose Down
DROP TABLE grammar CASCADE; 
DROP TABLE verb_conjugation; 