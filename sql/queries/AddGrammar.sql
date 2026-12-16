-- name: AddGrammaticalStructure :one
INSERT INTO grammar (id, grammatical_structure, english_meaning, date_added, date_modified)
VALUES (gen_random_uuid(), $1, $2, NOW(), NOW())
RETURNING *; 

-- name: AddVerbConjugation :one
INSERT INTO verb_conjugation (id, dictionary_form, polite_form, te_form, negative_form, potential_form, 
volitional_form, causative_form, passive_form, causative_passive_form, date_added, date_modified)
VALUES (gen_random_uuid(), $1, $2, $3,$4,$5,$6, $7,$8,$9, NOW(), NOW())
RETURNING *; 



