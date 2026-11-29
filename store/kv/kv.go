package kv

import (
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/prajat/go-redis/store"
)

type Store struct {
	mu      sync.RWMutex
	data    map[string]string
	maxSize int // 0 = unlimited
}

func NewStore(maxSize int) *Store {
	return &Store{
		data:    make(map[string]string),
		maxSize: maxSize,
	}
}

func (s *Store) Clone() *Store {
	cp := &Store{
		data:    make(map[string]string, len(s.data)),
		maxSize: s.maxSize,
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	for k, v := range s.data {
		cp.data[k] = v
	}

	return cp
}

// Keys returns every key currently in the store, sorted alphabetically.
func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keys := make([]string, 0, len(s.data))

	for key, _ := range s.data {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	return keys
}

func (s *Store) Get(key string) (string, error) {
	if key == "" {
		return "", store.ErrEmptyKey
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	time.Sleep(time.Millisecond)

	value, ok := s.data[key]
	if !ok {
		return "", fmt.Errorf("key %s does not exists", key)
	}

	return value, nil
}

func (s *Store) Set(key, value string) error {
	if key == "" {
		return store.ErrEmptyKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.data[key]
	if s.maxSize > 0 && len(s.data) >= s.maxSize && !exists {
		return fmt.Errorf("Set(%q): %w", key, store.ErrStoreFull)
	}

	s.data[key] = value
	return nil
}

func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
}

func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data)
}

// Incr increments the integer value stored at key by 1.
// if the key doesn't exist, its initialised to 0 before incrementing
// Mirrors Redis' INCR command
func (s *Store) Incr(key string) (int, error) {
	if key == "" {
		return 0, store.ErrEmptyKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	// READ
	current := 0
	if raw, ok := s.data[key]; ok {
		v, err := strconv.Atoi(raw) // string -> int
		if err != nil {
			return 0, fmt.Errorf("INCR %q: %w", key, err)
		}
		current = v
	}

	// MODIFY
	current++
	time.Sleep(time.Microsecond) // simulate some work

	// WRITE
	s.data[key] = strconv.Itoa(current) // int -> string

	return 0, nil
}
