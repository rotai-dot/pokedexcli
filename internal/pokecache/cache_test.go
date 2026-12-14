package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestCacheAddGet(t *testing.T) {
	cache := NewCache(time.Hour)

	key := "location1"
	expected := []byte("Pallet Town")

	cache.Add(key, expected)

	result, ok := cache.Get(key)

	if !ok {
		t.Fatal("expected key to exist")
	}

	if !bytes.Equal(result, expected) {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestCacheMissingKey(t *testing.T) {
	cache := NewCache(time.Hour)

	result, ok := cache.Get("missing")

	if ok {
		t.Error("expected key not to exist")
	}

	if result != nil {
		t.Errorf("expected nil, got %q", result)
	}
}

func TestCacheMultipleKeys(t *testing.T) {
	cache := NewCache(time.Hour)

	entries := map[string][]byte{
		"location1": []byte("Pallet Town"),
		"location2": []byte("Viridian City"),
		"location3": []byte("Pewter City"),
	}

	for key, val := range entries {
		cache.Add(key, val)
	}

	for key, expected := range entries {
		result, ok := cache.Get(key)

		if !ok {
			t.Errorf("expected key %q to exist", key)
			continue
		}

		if !bytes.Equal(result, expected) {
			t.Errorf("key %q: expected %q, got %q",
				key, expected, result)
		}
	}
}

func TestCacheOverwrite(t *testing.T) {
	cache := NewCache(time.Hour)

	cache.Add("location1", []byte("Pallet Town"))
	cache.Add("location2", []byte("Viridian City"))

	cache.Add("location1", []byte("Pewter City"))

	entries := map[string][]byte{
		"location1": []byte("Pewter City"),
		"location2": []byte("Viridian City"),
	}

	for key, expected := range entries {
		result, ok := cache.Get(key)

		if !ok {
			t.Errorf("expected key %q to exist", key)
			continue
		}

		if !bytes.Equal(result, expected) {
			t.Errorf("key %q: expected %q, got %q",
				key, expected, result)
		}
	}
}

func TestCacheFreshEntry(t *testing.T) {
	cache := NewCache(time.Second)

	key := "fresh"
	expected := []byte("Pikachu")

	cache.Add(key, expected)

	time.Sleep(20 * time.Millisecond)

	result, ok := cache.Get(key)

	if !ok {
		t.Fatal("fresh entry was removed prematurely")
	}

	if !bytes.Equal(result, expected) {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestCacheReaping(t *testing.T) {
	interval := 50 * time.Millisecond
	cache := NewCache(interval)

	key := "expired"

	cache.Add(key, []byte("Charmander"))

	deadline := time.Now().Add(2 * time.Second)

	for time.Now().Before(deadline) {
		result, ok := cache.Get(key)

		if !ok {
			if result != nil {
				t.Errorf("expected nil, got %q", result)
			}
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("expired entry was not removed")
}
