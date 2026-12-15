-- +goose Up 

CREATE TABLE part_of_speech (ID UUID PRIMARY KEY,
 part_of_speech TEXT  UNIQUE NOT NULL, date_added TIMESTAMP NOT NULL, date_modified TIMESTAMP NOT NULL);



CREATE TABLE vocabulary (id UUID PRIMARY KEY, 
word TEXT NOT NULL UNIQUE, 
kana_reading TEXT NOT NULL, 
english_meaning TEXT NOT NULL, 
part_of_speech TEXT NOT NULL,
--part_of_speech_id UUID UNIQUE NOT NULL,  
date_added TIMESTAMP NOT NULL, 
date_modified TIMESTAMP NOT NULL);
--CONSTRAINT fk_parts_of_speech FOREIGN KEY (part_of_speech_id) REFERENCES part_of_speech(id)); 


-- +goose Down
--CASCADE tells postgres to remove a table along with any dependent objects it has. 
DROP TABLE part_of_speech CASCADE ; 
DROP TABLE vocabulary; 