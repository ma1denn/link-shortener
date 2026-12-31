package link

type MemoryRepository struct {
	links map[string]string
}

func NewMemoryRepository() *MemoryRepository {
	links := make(map[string]string)
	return &MemoryRepository{links: links}
}
func (m *MemoryRepository) Save(code, url string) {
	m.links[code] = url
}
func (m *MemoryRepository) Get(code string) (string, bool) {
	url, ok := m.links[code]
	return url, ok
}
