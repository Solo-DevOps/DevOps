package users

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/Solo-DevOps/DevOps/backend/internal/database"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	db, err := database.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	store := NewStore(db)
	store.cost = bcrypt.MinCost // keep the tests fast
	return store
}

func TestCreateHashesPassword(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	if err := store.Create(ctx, "alice", "alice@example.com", "secret"); err != nil {
		t.Fatalf("Create returned an error: %v", err)
	}

	var stored string
	if err := store.db.QueryRowContext(ctx, "SELECT password FROM users WHERE username = 'alice'").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == "secret" || !strings.HasPrefix(stored, "$2") {
		t.Fatalf("password is not stored as a bcrypt hash: %q", stored)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored), []byte("secret")); err != nil {
		t.Fatal("stored hash does not match the password")
	}
}

func TestCreateSaltsHashes(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	for _, name := range []string{"alice", "bob"} {
		if err := store.Create(ctx, name, name+"@example.com", "same-password"); err != nil {
			t.Fatal(err)
		}
	}

	var distinct int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(DISTINCT password) FROM users").Scan(&distinct); err != nil {
		t.Fatal(err)
	}
	if distinct != 2 {
		t.Fatal("two users with the same password must get different hashes")
	}
}

func TestCreateRejectsTakenUsernameAndEmail(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	if err := store.Create(ctx, "alice", "alice@example.com", "secret"); err != nil {
		t.Fatal(err)
	}
	if err := store.Create(ctx, "alice", "other@example.com", "secret"); !errors.Is(err, ErrUsernameTaken) {
		t.Errorf("expected ErrUsernameTaken, got %v", err)
	}
	if err := store.Create(ctx, "other", "alice@example.com", "secret"); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("expected ErrEmailTaken, got %v", err)
	}
}

func TestCreateIsSafeFromSQLInjection(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	name := "x'); DROP TABLE users; --"
	if err := store.Create(ctx, name, "x@example.com", "secret"); err != nil {
		t.Fatalf("Create returned an error: %v", err)
	}
	var count int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE username = ?", name).Scan(&count); err != nil {
		t.Fatalf("users table is gone: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected the username to be stored literally, got %d rows", count)
	}
}

func TestValidate(t *testing.T) {
	valid := Registration{Username: "alice", Email: "alice@example.com", Password: "secret", Password2: "secret"}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid registration rejected: %v", err)
	}

	tests := map[string]func(r *Registration){
		"missing username":  func(r *Registration) { r.Username = "" },
		"missing email":     func(r *Registration) { r.Email = "" },
		"invalid email":     func(r *Registration) { r.Email = "not-an-email" },
		"missing password":  func(r *Registration) { r.Password, r.Password2 = "", "" },
		"passwords differ":  func(r *Registration) { r.Password2 = "other" },
		"password too long": func(r *Registration) { r.Password = strings.Repeat("a", 73); r.Password2 = r.Password },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			r := valid
			change(&r)
			if err := r.Validate(); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
