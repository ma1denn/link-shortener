package link

import (
	"testing"
)

func TestMemoryRepository(t *testing.T) {
	repo := NewMemoryRepository()
	if !repo.Save("abc", "https://google.com") {
		t.Fatal("Error: can not save into the memory")
	}

	if repo.Save("abc", "https://amazon.com") {
		t.Fatal("Error: dublicate")
	}
	url, ok := repo.Get("abc")
	if !ok || url != "https://google.com" {
		t.Fatal("Error: can not get the URL")
	}
}
