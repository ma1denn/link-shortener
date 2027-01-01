package link

import (
	"testing"
)

func TestMemoryRepository(t *testing.T) {
	repo := NewMemoryRepository()
	if !repo.Save("abc", "https://google.com") {
		t.Fatal("failed save into the memory")
	}

	if repo.Save("abc", "https://amazon.com") {
		t.Fatal("dublicate")
	}
	url, ok := repo.Get("abc")
	if !ok || url != "https://google.com" {
		t.Fatal("failed get the URL")
	}
}
