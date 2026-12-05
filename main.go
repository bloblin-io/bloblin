package main

import (
	"errors"
	"log"
	"net/http"
	"object-storage/internal/db"
	"object-storage/internal/server"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	}
	database := db.Connect()
	db.Init(database)
	router := server.NewRouter(database)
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
