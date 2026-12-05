package db

import (
	"log"
	"os"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func Connect() *gorm.DB {
	dbFile := os.Getenv("SQLITE_DB_FILE")
	db, err := gorm.Open(sqlite.Open(dbFile), &gorm.Config{})
	if err != nil {
		log.Fatal("Error while connecting to the database.")
	}
	return db
}

func Init(db *gorm.DB) {

}
