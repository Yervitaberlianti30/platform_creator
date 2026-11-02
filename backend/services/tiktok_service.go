package services

import (
	"errors"
	"strings"
)

type TikTokService struct{}

func NewTikTokService() *TikTokService {
	return &TikTokService{}
}

func (s *TikTokService) ValidateContentURL(url string) error {
	url = strings.TrimSpace(url)

	if url == "" {
		return errors.New("link TikTok tidak boleh kosong")
	}

	if !strings.Contains(url, "tiktok.com") {
		return errors.New("link yang dimasukkan bukan link TikTok")
	}

	return nil
}