package users

import (
	"context"
	"errors"
	"testing"
)

func newStoreWithAlice(t *testing.T) *Store {
	t.Helper()
	store := newTestStore(t)
	if err := store.Create(context.Background(), "alice", "alice@example.com", "secret"); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestAuthenticateValidLogin(t *testing.T) {
	store := newStoreWithAlice(t)

	user, err := store.Authenticate(context.Background(), "alice", "secret")
	if err != nil {
		t.Fatalf("Authenticate returned an error: %v", err)
	}
	if user.Username != "alice" || user.Email != "alice@example.com" || user.ID == 0 {
		t.Fatalf("unexpected user: %+v", user)
	}
}

func TestAuthenticateInvalidUsername(t *testing.T) {
	store := newStoreWithAlice(t)

	_, err := store.Authenticate(context.Background(), "bob", "secret")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthenticateInvalidPassword(t *testing.T) {
	store := newStoreWithAlice(t)

	_, err := store.Authenticate(context.Background(), "alice", "wrong")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthenticateIsNotVulnerableToSQLInjection(t *testing.T) {
	store := newStoreWithAlice(t)

	_, err := store.Authenticate(context.Background(), "' OR '1'='1", "secret")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestByID(t *testing.T) {
	store := newStoreWithAlice(t)
	ctx := context.Background()
	alice, err := store.Authenticate(ctx, "alice", "secret")
	if err != nil {
		t.Fatal(err)
	}

	user, err := store.ByID(ctx, alice.ID)
	if err != nil {
		t.Fatalf("ByID returned an error: %v", err)
	}
	if user != alice {
		t.Fatalf("expected %+v, got %+v", alice, user)
	}

	if _, err := store.ByID(ctx, alice.ID+1000); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
