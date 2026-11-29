Updated README content to include this file too:

````md
# go-redis

A small Go project that demonstrates a Redis-like in-memory key-value store and command dispatcher.

## Overview

This project includes:

- a thread-safe in-memory key-value store
- Redis-style command dispatching
- support for basic operations like `SET`, `GET`, and `INCR`
- replay of commands during boot using parallel execution

It is built as a learning project around Go interfaces, concurrency, and storage abstractions.

## Features

- Thread-safe in-memory store with `sync.RWMutex`
- Optional max-size limit for the store
- Store cloning support
- Sorted key listing
- Redis-like `GET`, `SET`, and `INCR`
- Command dispatcher for store operations
- Parallel command restore/replay on startup
- Basic error handling for invalid keys, full store, and unknown commands

## Project Components

### `command.go`

This file defines the command layer:

- `Command` represents a Redis-like operation with:
  - `Op`
  - `Key`
  - `Value`
- `dispatch` routes a command to the appropriate store method
- `RestoreOnBoot` replays commands in parallel using goroutines
- Unknown operations return an error

### `store/kv.go`

This file implements the in-memory store:

- `Store` holds the data map, read/write lock, and optional capacity limit
- `NewStore(maxSize int)` creates a new store
- `Clone()` returns a copy of the store
- `Keys()` returns all keys sorted alphabetically
- `Get()` reads a value by key
- `Set()` inserts or updates a value
- `Delete()` removes a key
- `Len()` returns the number of stored items
- `Incr()` increments an integer value stored as a string

## Supported Operations

- `SET key value`
- `GET key`
- `INCR key`

## How It Works

1. A command is parsed into a `Command` struct.
2. `dispatch` maps the command to the relevant store method.
3. The store performs thread-safe reads and writes.
4. `RestoreOnBoot` replays commands concurrently.
5. Errors are collected and printed.

## Example

```go
s := kv.NewStore(0)

_ = s.Set("name", "Rajat")

value, err := s.Get("name")
if err != nil {
    panic(err)
}

fmt.Println(value)

n, err := s.Incr("counter")
if err != nil {
    panic(err)
}

fmt.Println(n)
```
````

## Notes

- `Get` returns an error if the key does not exist.
- `Set` respects the configured `maxSize` if one is set.
- `Incr` treats missing keys as `0` before incrementing.
- This is not production Redis; it is a simplified educational implementation.

## Project Structure

```text
go-redis/
├── command.go
├── store/
│   └── kv.go
└── README.md
```
