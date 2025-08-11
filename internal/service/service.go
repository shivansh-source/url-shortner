package service

import (
	"crypto/sha1"
	"encoding/base64"

	"github.com/shivansh/url-shortner/internal/datastore"
)

type URLService struct {
	store datastore.Store
}

func NewURLService(s datastore.Store) *URLService {
	return &URLService{store: s}
}

func (s *URLService) Shorten(originalURL string) (string, error) {
	// Generate a short code via SHA1 + base64
	hasher := sha1.New()
	hasher.Write([]byte(originalURL))
	raw := base64.URLEncoding.EncodeToString(hasher.Sum(nil))
	code := raw[:8] // use first 8 chars
	if err := s.store.Save(code, originalURL); err != nil {
		return "", err
	}
	return code, nil
}

func (s *URLService) Resolve(code string) (string, error) {
	return s.store.Get(code)
}
