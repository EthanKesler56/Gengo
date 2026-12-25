# Introduction 

I learned that you can have structs nested within structs by doing something akin to the following. 


Declare a struct 
```
type VocabularyWordResponse struct {
	Success bool            `json:"success"`
	Message string          `json:"message,omitempty"`
	Data    *VocabularyWord `json:"data,omitempty"` // ← Nested vocabulary word! Take notes on. 
} 
```


