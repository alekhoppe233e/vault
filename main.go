package main

import (
	"fmt"
	"sync"
)

// PathLockManager handles serialization of requests per path
type PathLockManager struct {
	mu    sync.Mutex
	locks map[string]*sync.Mutex
}

func (m *PathLockManager) GetLock(path string) *sync.Mutex {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.locks == nil {
		m.locks = make(map[string]*sync.Mutex)
	}
	if _, ok := m.locks[path]; !ok {
		m.locks[path] = &sync.Mutex{}
	}
	return m.locks[path]
}

var lockManager = &PathLockManager{}

func main() {
	fmt.Println("Hello, Bounty Hunter!")
	// Example usage of the lock for a PATCH operation:
	// path := "secret/data/my-secret"
	// lock := lockManager.GetLock(path)
	// lock.Lock()
	// defer lock.Unlock()
	// ... perform read-modify-write ...
}