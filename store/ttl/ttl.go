package ttl

import (
	"fmt"
	"sort"
	"time"

	"github.com/prajat/go-redis/store"
)

// TTLStore - a second engine that expires keys automatically.
// TTLStore wraaps a map but adds an expiry time to every value.
// Get returns ErrKeyNotFound for expired keys, exactly like a missing key.

type TTLStore struct {
	data map[string]ttlEntry
	ttl  time.Duration
}

type ttlEntry struct {
	value     string
	expiresAt time.Time
}

func NewTTLStore(ttl time.Duration) *TTLStore {
	return &TTLStore{
		data: make(map[string]ttlEntry),
		ttl:  ttl,
	}
}

func (t *TTLStore) Keys() []string {
	keys := make([]string, 0, len(t.data))

	for key, _ := range t.data {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	return keys
}

func (t *TTLStore) Set(key, value string) error {
	if key == "" {
		return store.ErrEmptyKey
	}

	t.data[key] = ttlEntry{
		value:     value,
		expiresAt: time.Now().Add(t.ttl),
	}

	return nil
}

func (t *TTLStore) Get(key string) (string, error) {
	if key == "" {
		return "", store.ErrEmptyKey
	}

	entry, ok := t.data[key]
	if !ok || time.Now().After(entry.expiresAt) {
		// lazy eviction - no background job scanning for expired keys
		// delete on demnand
		delete(t.data, key)

		return "", fmt.Errorf("key %s doest not exists", key)
	}

	return entry.value, nil
}

func (t *TTLStore) Delete(key string) {
	delete(t.data, key)
}

func (t *TTLStore) Len() int { return len(t.data) }
