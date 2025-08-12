package main

import (
	"fmt"
	"log"
	"net/http"
	"os" 
	"github.com/ypavanr/stack-block/backend/db"
	"github.com/gorilla/mux"
)

func main() {
	
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	if dbUser == "" {
		dbUser = "postgres"
	}
	if dbPassword == "" {
		dbPassword = "5436" 
	}
	if dbHost == "" {
		dbHost = "localhost"
	}
	if dbPort == "" {
		dbPort = "5432"
	}
	if dbName == "" {
		dbName = "stack_block" 
	}

	
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	db.ConnectDB(connStr)
	defer db.CloseDB()

	router := mux.NewRouter()

	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Backend is running!")
	})

	router.HandleFunc("/server-time", func(w http.ResponseWriter, r *http.Request) {
		serverTime, err := db.GetServerTime()
		if err != nil {
			http.Error(w, fmt.Sprintf("Error getting server time: %v", err), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "Current server time from DB: %s\n", serverTime)
	})

	port := ":3000"
	fmt.Printf("Server starting on port %s\n", port)
	fmt.Printf("http://localhost%s",port)
	log.Fatal(http.ListenAndServe(port, router))
}
