package db

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/bloblin-io/bloblin/internal/bucket"
	"github.com/bloblin-io/bloblin/internal/user"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect() *gorm.DB {
	dbFile := os.Getenv("SQLITE_DB_FILE")
	separator := "?"
	if strings.Contains(dbFile, "?") {
		separator = "&"
	}
	db, err := gorm.Open(sqlite.Open(dbFile+separator+"_pragma=foreign_keys(1)"), &gorm.Config{
		Logger: logger.New(log.Default(), logger.Config{
			SlowThreshold:        200 * time.Millisecond,
			LogLevel:             logger.Warn,
			ParameterizedQueries: true,
		}),
	})
	if err != nil {
		log.Fatalf("Error while connecting to the database: %v", err)
	}
	return db
}

func Init(db *gorm.DB) error {
	return db.AutoMigrate(&user.User{}, &bucket.Bucket{}, &user.RefreshToken{})
}
