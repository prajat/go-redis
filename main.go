package main

import (
	"fmt"

	"github.com/prajat/go-redis/store"
	"github.com/prajat/go-redis/store/kv"
)

func main() {
	fmt.Println("go-redis - Go Key Value store project")

	s := kv.NewStore(0)
	s.Set("pageviews", "0") // landing page views

	const hits = 1000
	cmds := make([]Command, hits)
	for i := range cmds {
		cmds[i] = Command{Op: "INCR", Key: "pageviews"}
	}

	cmds = append(cmds,
		Command{Op: "INCR", Key: ""},         // empty key
		Command{Op: "WAT", Key: "pageviews"}, // unknown op
	)

	RestoreOnBoot(s, cmds)

	got, _ := s.Get("pageviews")
	fmt.Printf("expected: %d\n", hits)
	fmt.Printf("got:      %s\n", got)

	/*cmds := []Command{
		{Op: "SET", Key: "env", Value: "Production"},
		{Op: "SET", Key: "version", Value: "0.0.1"},
		{Op: "SET", Key: "debug", Value: "true"},
		{Op: "GET", Key: "env"},
		{Op: "SET", Key: "region", Value: "eu-west-1"},
		{Op: "GET", Key: "version"},
	}

	s := kv.NewStore(0)
	RestoreOnBoot(s, cmds)

	fmt.Println("restored, store size:", s.Len())
	fmt.Println("keys:", s.Keys())*/

	/*kvStore := kv.NewStore(20)
	PopulateDefaults(kvStore)

	newStore := kvStore.Clone()
	newStore.Set("env", "production")

	fmt.Println(kvStore)
	fmt.Println(newStore)*/

	/*s := CreateStore()

	metrics := NewMetricsMiddleware(s) // metrics wraps logging wraps kv

	encrypted, err := store.SetKeyWithEncryption(metrics, "a", "hey can you see me")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(encrypted) // should be encrypted

	metrics.Report() // print anlaytics*/
}

func PopulateDefaults(s store.Storer) error {
	defaults := map[string]string{
		"env":     "development",
		"version": "0.0.1",
		"debug":   "true",
	}

	for k, v := range defaults {
		if err := s.Set(k, v); err != nil {
			return fmt.Errorf("PopulateDefaults: %w", err)
		}
	}

	return nil
}

/*func CreateStore() store.Storer {
plain := kv.NewStore(20)
logger := NewLoggingMiddleware(plain)

return logger
}*/
