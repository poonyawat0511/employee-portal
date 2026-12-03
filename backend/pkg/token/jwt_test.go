package token

import (
	"testing"
	"time"
)

func TestIssueParse_RoundTrip(t *testing.T) {
	tok, err := Issue("secret", "emp-1", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	id, err := Parse("secret", tok)
	if err != nil || id != "emp-1" {
		t.Fatalf("got %q, %v", id, err)
	}
}

func TestParse_Expired(t *testing.T) {
	tok, _ := Issue("secret", "emp-1", -time.Minute)
	if _, err := Parse("secret", tok); err == nil {
		t.Fatal("expected error for expired token")
	}
}

func TestParse_WrongSecret(t *testing.T) {
	tok, _ := Issue("secret", "emp-1", time.Hour)
	if _, err := Parse("other", tok); err == nil {
		t.Fatal("expected error for wrong secret")
	}
}
