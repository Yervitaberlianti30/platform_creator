package services

import (
	"errors"
	"strings"
)

type InstagramService struct{}

func NewInstagramService() *InstagramService {
	return &InstagramService{}
}

func (s *InstagramService) ValidateContentURL(url string) error {
	url = strings.TrimSpace(url)

	if url == "" {
		return errors.New("link Instagram tidak boleh kosong")
	}

	if !strings.Contains(url, "instagram.com") && !strings.Contains(url, "instagr.am") {
		return errors.New("link yang dimasukkan bukan link Instagram")
	}

	return nil
}