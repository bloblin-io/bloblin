package db

import (
	"path/filepath"
	"testing"

	"github.com/bloblin-io/bloblin/internal/bucket"
	"github.com/bloblin-io/bloblin/internal/user"
)

func TestInitCreatesBucketOwnershipConstraints(t *testing.T) {
	t.Setenv("SQLITE_DB_FILE", filepath.Join(t.TempDir(), "storage.db"))
	database := Connect()
	connection, err := database.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })

	if err := Init(database); err != nil {
		t.Fatal(err)
	}
	if database.Migrator().HasColumn(&bucket.Bucket{}, "is_public") {
		t.Fatal("fresh database has a visibility column")
	}

	owner := user.User{Username: "owner"}
	if err := database.Create(&owner).Error; err != nil {
		t.Fatal(err)
	}
	photos := bucket.Bucket{Name: "photos", UserID: owner.ID}
	if err := database.Create(&photos).Error; err != nil {
		t.Fatal(err)
	}
	if err := Init(database); err != nil {
		t.Fatal(err)
	}
	var saved bucket.Bucket
	if err := database.First(&saved, photos.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Name != photos.Name || saved.UserID != owner.ID {
		t.Fatalf("unexpected bucket after reinitializing: %+v", saved)
	}
	if err := database.Exec("UPDATE buckets SET user_id = NULL WHERE id = ?", photos.ID).Error; err == nil {
		t.Fatal("expected a bucket to require an owner")
	}
	if err := database.Exec("UPDATE buckets SET user_id = ? WHERE id = ?", owner.ID+1, photos.ID).Error; err == nil {
		t.Fatal("expected a bucket to reject an unknown owner")
	}
	if err := database.Delete(&owner).Error; err == nil {
		t.Fatal("expected the database to prevent deletion of a user who owns a bucket")
	}
}
