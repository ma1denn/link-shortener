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
func (m *MemoryRepository) Save(code, url string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.links[code]; ok {
		m.links[code] = url
		return false
	}
	m.links[code] = url
	return true
}
func (m *MemoryRepository) Get(code string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	url, ok := m.links[code]
	return url, ok
}
