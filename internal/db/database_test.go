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

func TestInitMigratesExistingUsers(t *testing.T) {
	t.Setenv("SQLITE_DB_FILE", filepath.Join(t.TempDir(), "storage.db"))
	database := Connect()
	connection, err := database.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	if err := database.Exec(`CREATE TABLE users (
		id integer PRIMARY KEY AUTOINCREMENT, username text NOT NULL, password text, created_at datetime
	)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.Exec(`INSERT INTO users (id, username, password) VALUES (42, 'existing', 'stored-hash')`).Error; err != nil {
		t.Fatal(err)
	}
	if err := Init(database); err != nil {
		t.Fatal(err)
	}
	var account user.User
	if err := database.First(&account, 42).Error; err != nil {
		t.Fatal(err)
	}
	if account.Username != "existing" || account.PasswordHash != "stored-hash" || account.LastLogoutAt != nil {
		t.Fatalf("unexpected account after migration: %+v", account)
	}
	if !database.Migrator().HasColumn(&user.User{}, "last_logout_at") || !database.Migrator().HasTable(&user.RefreshToken{}) {
		t.Fatal("the migration must create the logout column and refresh token table")
	}
}
