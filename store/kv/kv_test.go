package kv

import (
	"errors"
	"reflect"
	"testing"

	st "github.com/prajat/go-redis/store"
)

func TestKeys_ReturnsAllKeysSorted(t *testing.T) {
	store := NewStore(3)
	store.Set("charlie", "3")
	store.Set("alpha", "1")
	store.Set("bravo", "2")

	got := store.Keys()
	want := []string{"alpha", "bravo", "charlie"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Keys() = %v, want %v", got, want)
	}
}

func TestSetGet_EmptyKeys(t *testing.T) {
	store := NewStore(2)

	if _, err := store.Get(""); err == nil || !errors.Is(err, st.ErrEmptyKey) {
		t.Error("Get() failed")
	}
}

func TestKeys_EmptyStore(t *testing.T) {
	store := NewStore(2)

	got := store.Keys()
	if len(got) != 0 {
		t.Errorf("Keys() on empty store =%v, want empty slice", got)
	}
}

func TestSetGet_RoundTrip(t *testing.T) {
	store := NewStore(2)
	store.Set("hello", "world")

	if val, err := store.Get("hello"); err != nil || val != "world" {
		t.Error("Get() failed")
	}

	if val, err := store.Get("missing"); err == nil || val != "" {
		t.Error("Get() failed")
	}
}

// TODO: Table driven set
func TestDelete(t *testing.T) {

}
