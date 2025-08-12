package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)


var DB *sql.DB

func ConnectDB(dataSourceName string) {
	var err error
	DB, err = sql.Open("postgres", dataSourceName)
	if err != nil {
		log.Fatalf("Error opening database connection: %v", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatalf("Error connecting to the database: %v", err)
	}

	fmt.Println("Successfully connected to PostgreSQL database!")


}


func CloseDB() {
	if DB != nil {
		err := DB.Close()
		if err != nil {
			log.Printf("Error closing database connection: %v", err)
		} else {
			fmt.Println("Database connection closed.")
		}
	}
}


func GetServerTime() (string, error) {
	var serverTime string
	err := DB.QueryRow("SELECT NOW()").Scan(&serverTime)
	if err != nil {
		return "", fmt.Errorf("error querying server time: %v", err)
	}
	return serverTime, nil
}
