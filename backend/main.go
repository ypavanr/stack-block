package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/gorilla/handlers" 
	appHandlers "github.com/ypavanr/stack-block/backend/handlers"
	"github.com/ypavanr/stack-block/backend/db"
	"github.com/ypavanr/stack-block/backend/repository"
	"github.com/ypavanr/stack-block/backend/services"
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

	blockRepo := repository.NewBlockRepository(db.DB)
	tagRepo := repository.NewTagRepository(db.DB)

	blockService := service.NewBlockService(blockRepo, tagRepo)
	tagService := service.NewTagService(tagRepo)

	blockHandler := appHandlers.NewBlockHandler(blockService)
	tagHandler := appHandlers.NewTagHandler(tagService)

	router := mux.NewRouter()

	// Routes
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Backend is running!")
	})
	router.HandleFunc("/blocks", blockHandler.CreateBlock).Methods("POST")
	router.HandleFunc("/blocks", blockHandler.ListBlocks).Methods("GET")
	router.HandleFunc("/blocks/search", blockHandler.SearchBlocks).Methods("GET")
	router.HandleFunc("/tags", tagHandler.CreateTag).Methods("POST")
	router.HandleFunc("/tags", tagHandler.ListTags).Methods("GET")

	// CORS setup
	headersOk := handlers.AllowedHeaders([]string{"X-Requested-With", "Content-Type", "Authorization"})
	originsOk := handlers.AllowedOrigins([]string{"*"})
	methodsOk := handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})

	port := ":3000"
	fmt.Printf("Server starting on port %s\n", port)
	log.Fatal(http.ListenAndServe(port, handlers.CORS(headersOk, originsOk, methodsOk)(router)))
}
