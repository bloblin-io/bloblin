package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/bloblin-io/bloblin/internal/auth"
	"github.com/bloblin-io/bloblin/internal/db"
	"github.com/bloblin-io/bloblin/internal/server"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	}
	tokens, err := auth.NewJWT(os.Getenv("JWT_SECRET"))
	if err != nil {
		log.Fatal(err)
	}
	database := db.Connect()
	if err := db.Init(database); err != nil {
		log.Fatalf("Error while migrating the database: %v", err)
	}
	router := server.NewRouter(database, tokens)
	port := os.Getenv("APP_PORT")
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Starting Bloblin server on http://localhost:%s", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}

}
