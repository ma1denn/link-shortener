package link

import (
	"sync"
)

type MemoryRepository struct {
	links map[string]string
	mu    sync.RWMutex
}

func NewMemoryRepository() *MemoryRepository {
	links := make(map[string]string)
	return &MemoryRepository{links: links}
}
func (m *MemoryRepository) Save(code, url string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.links[code] = url
}
func (m *MemoryRepository) Get(code string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	url, ok := m.links[code]
	return url, ok
}
