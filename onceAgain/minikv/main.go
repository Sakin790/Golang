package main

import (
	"errors"
	"fmt"
	"sync"
)


var ErrKeyNotFound = errors.New("key not found")

type Store struct {
	mu   sync.RWMutex
	data map[string]string
}




func NewStore() *Store {
	return &Store{
		data: make(map[string]string),
	}
}

func (s *Store) Set(key, val string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = val
}

func (s *Store) Get(key string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	val, ok := s.data[key]
	if !ok {
		return "", ErrKeyNotFound
	}
	return val, nil
}

func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
}

func main() {
	kv := NewStore()

	kv.Set("env", "dev")
	kv.Set("proxy", "caddy")

	if val, err := kv.Get("proxy"); err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("proxy =", val)
	}

	kv.Delete("env")

	if _, err := kv.Get("env"); errors.Is(err, ErrKeyNotFound) {
		fmt.Println("env properly deleted")
	}
}
