package db

import (
	"log"
	"object-storage/internal/bucket"
	"os"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func Connect() *gorm.DB {
	dbFile := os.Getenv("SQLITE_DB_FILE")
	db, err := gorm.Open(sqlite.Open(dbFile), &gorm.Config{})
	if err != nil {
		log.Fatalf("Error while connecting to the database: %v", err)
	}
	return db
}

func Init(db *gorm.DB) {
	db.AutoMigrate(&bucket.Bucket{})
}
