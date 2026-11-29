package store

import (
	"encoding/base64"
	"errors"
)

var ErrStoreFull = errors.New("store is full")
var ErrEmptyKey = errors.New("key is mandatory")
var ErrKeyDoesNotExist = errors.New("Key does not exist")

type Storer interface {
	Get(string) (string, error)
	Set(string, string) error
	Keys() []string
	Delete(string)
	Len() int
	Incr(string) (int, error)
}

func SetKeyWithEncryption(store Storer, key, val string) (string, error) {
	encoded := base64.StdEncoding.EncodeToString([]byte(val))
	if err := store.Set(key, encoded); err != nil {
		return "", err
	}

	return store.Get(key)
}
