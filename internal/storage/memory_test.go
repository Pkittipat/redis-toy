package storage

import "testing"

func TestMemorySetAndGet(t *testing.T) {
	store := NewMemory()

	store.Set("name", "redis-toy")

	value, ok := store.Get("name")
	if !ok {
		t.Fatal("expected key to exist")
	}
	if value != "redis-toy" {
		t.Fatalf("expected value %q, got %q", "redis-toy", value)
	}
}

func TestMemoryGetMissingKey(t *testing.T) {
	store := NewMemory()

	value, ok := store.Get("missing")
	if ok {
		t.Fatal("expected missing key to return ok=false")
	}
	if value != "" {
		t.Fatalf("expected empty value for missing key, got %q", value)
	}
}
