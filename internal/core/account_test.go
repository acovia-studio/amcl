package core

import (
	"regexp"
	"testing"
)

func TestOfflineUUID(t *testing.T) {
	uuid := OfflineUUID("Steve")
	pattern := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-3[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if !pattern.MatchString(uuid) {
		t.Fatalf("not a v3 UUID: %s", uuid)
	}
	if OfflineUUID("Steve") != uuid {
		t.Fatal("offline UUID is not stable")
	}
	if OfflineUUID("Alex") == uuid {
		t.Fatal("different names produced the same UUID")
	}
}

func TestNormalizeUUID(t *testing.T) {
	want := "5627dd98-e6be-3c21-b8a8-e92344183641"
	got := NormalizeUUID("5627DD98E6BE3C21B8A8E92344183641")
	if got != want {
		t.Fatalf("NormalizeUUID() = %q, want %q", got, want)
	}
	if NormalizeUUID("not-a-uuid") != "" {
		t.Fatal("invalid UUID was accepted")
	}
}

func TestNewOfflineAccount(t *testing.T) {
	account, err := NewOfflineAccount("  Steve  ")
	if err != nil {
		t.Fatal(err)
	}
	if account.Name != "Steve" || account.Type != AccountOffline {
		t.Fatalf("unexpected account: %#v", account)
	}
	if _, err := NewOfflineAccount(""); err == nil {
		t.Fatal("empty name was accepted")
	}
	if _, err := NewOfflineAccount("this-name-is-too-long"); err == nil {
		t.Fatal("long name was accepted")
	}
}
