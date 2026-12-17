#Introduction
Below I explain what each snippet/line of code does in my program. This is done to help me better understand the code myself (as I am still learning) 

package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"main.go/internal/database"
)

// Struct to hold stateful in-memory data that needs to be tracked.
// db *database.Queries is a variable that holds the address of database.Queries. 
// database.Queries is generated from the 'sqlc generate' command, after you give it the sqlc.yaml file I THINK*. 
//Queries (part of the database package) is a struct that holds the variable db which is of the type DBTX which is an 
//interface - which are a collection of method signatures. 
//And a type "implaements an interface if it has methods that match the interface's methods. - Explanation comes from Boot.dev.
// DBTX has methods that come from the context package (context is what tells the server that an HTTP request has been cancelled and similar things to my knowledge.)
//The DBTX methods 'help'/do all of the SQL calling (check) 
type apiConfig struct {
	db *database.Queries 
}
//godotenv
func main() {
//gotdotenv loads an env file into your environment to use. 
	godotenv.Load()
	//dbURL holds the variable of the database URL "DB_URL"
	dbURL := os.Getenv("DB_URL")
	
//db opens a connection to a given database, (which in this case is the database retrieved from the "DB_URL" enviornment variable.) 
//A database driver translates the requests made by an application into a language that the database understands. 
//Without this component, software tools would struggle to interact with databases efficiently and effectively.  - ("https://www.dbvis.com/thetable/what-is-a-database-driver-and-how-it-works/")

//Open opens a database specified by its database driver name and a driver-specific data source name, usually consisting of at least a
//database name and connection information.

	//sql.Open takes two variables (database driver, and the datasource itself (dbURL)  
	// it processes the function with the passed parameters and returns a pointer of type "DB" which handles connections to the datasource itself. 
	//*DB means point to the original db connection and not a copy. Additionally, sql.Open also returns an error The error built-in interface type is the conventional interface for
//representing an error condition, with the nil value representing no error. - ("https://pkg.go.dev/builtin#error", https://pkg.go.dev/database/sql#DB)

	
	//So if error doesn't equal "nil" meaning there is an error present of some sort; log.Fatal  -> kill the process and write a log statement stating that a connection couldn't be made 
	//to the database citing the err returned in sql.Open as the cause. 
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Couldn't connect to database", err)
	}
//Create a new variable 'dbQueries' that holds the value of the func 'New'
// which takes the connection to the given database 'db' abd returns a pointer to a 'Queries' struct  (done so that the originial queries struct is modified, rather than a copy of it. 
//Generated from sqlc.
	dbQueries := database.New(db)

	const port = "8080"
	//instantiating an instance of the apiConfig struct where db is of type dbQueries.  This kinda makes sense but is hazy. 
	apiCfg := apiConfig{db: dbQueries}

	//Handles incoming requests
	mux := http.NewServeMux()
	//Health Check to see if server is ready to receive traffic.
	//Registers handlers at endpoints and specifies the allowed methods that can be included in an incoming request. Then, tells the program that when each API is called, w
	//which function should be called to handle said request. 
	mux.HandleFunc("GET /api/healthz", apiCfg.handlerReadiness)
	mux.HandleFunc("POST /api/partofspeech", apiCfg.AddPartOfSpeech)
	mux.HandleFunc("POST  /api/vocab", apiCfg.AddVocabulary)
	//mux.HandleFunc("GET /api/GetAllVocab", apiCfg.GetAllPartsOfSpeech)
	mux.HandleFunc("POST /api/grammar", apiCfg.AddGrammar)
	mux.HandleFunc("POST /api/verb_conjugation", apiCfg.AddVerbConjugation)
	mux.HandleFunc("POST /api/kanji", apiCfg.AddKanji)

//creating 'localhost:8080' and then srv.ListenAndServe() starts the web server at 'localhost:8080.'
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
	srv.ListenAndServe()
}