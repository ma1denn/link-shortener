package link

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
)

type Service struct {
	repo *MemoryRepository
}

func generateCode() (string, error) {
	buf := make([]byte, 6)
	_, err := rand.Read(buf)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func NewService(repo *MemoryRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(url string) (string, error) {
	for i := 0; i < 5; i++ {
		code, err := generateCode()
		if err != nil {
			return "", err
		}
		if s.repo.Save(code, url) {
			return code, nil
		}

	}
	return "", errors.New("failed to generate unique code")
}

func (s *Service) Resolve(code string) (string, bool) {
	return s.repo.Get(code)
}
