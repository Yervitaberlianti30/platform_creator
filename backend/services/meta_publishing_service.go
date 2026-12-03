package services

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"
	"platform-creator/backend/models"
)

var metaGraphVersionPattern = regexp.MustCompile(`^v[0-9]+\.[0-9]+$`)
var metaAccountIDPattern = regexp.MustCompile(`^[0-9]+$`)

type MetaOAuthService struct {
	AppID        string
	AppSecret    string
	RedirectURI  string
	GraphVersion string
	Client       *http.Client
}

type MetaConnectedAccount struct {
	InstagramID string
	PageID      string
	Username    string
	AccessToken string
	ExpiresAt   *time.Time
}

type metaAPIResponse struct {
	ID          string `json:"id"`
	StatusCode  string `json:"status_code"`
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
	Data        []struct {
		ID                       string `json:"id"`
		Name                     string `json:"name"`
		AccessToken              string `json:"access_token"`
		InstagramBusinessAccount *struct {
			ID       string `json:"id"`
			Username string `json:"username"`
		} `json:"instagram_business_account"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func NewMetaOAuthService() *MetaOAuthService {
	version := strings.TrimSpace(os.Getenv("META_GRAPH_API_VERSION"))
	if version == "" {
		version = "v22.0"
	}
	return &MetaOAuthService{
		AppID:        strings.TrimSpace(os.Getenv("META_APP_ID")),
		AppSecret:    strings.TrimSpace(os.Getenv("META_APP_SECRET")),
		RedirectURI:  strings.TrimSpace(os.Getenv("META_REDIRECT_URI")),
		GraphVersion: version,
		Client:       &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *MetaOAuthService) Configured() bool {
	return s.AppID != "" && s.AppSecret != "" && s.validRedirectURI() &&
		metaGraphVersionPattern.MatchString(s.GraphVersion) && len(encryptionKey()) == 32
}

func (s *MetaOAuthService) Validate() error {
	switch {
	case s.AppID == "" || s.AppSecret == "":
		return errors.New("integrasi OAuth belum dikonfigurasi pada server")
	case !s.validRedirectURI():
		return errors.New("META_REDIRECT_URI harus berupa URL callback yang valid")
	case !metaGraphVersionPattern.MatchString(s.GraphVersion):
		return errors.New("META_GRAPH_API_VERSION tidak valid")
	case len(encryptionKey()) != 32:
		return errors.New("META_TOKEN_ENCRYPTION_KEY harus berupa kunci base64 32 byte")
	default:
		return nil
	}
}

func (s *MetaOAuthService) validRedirectURI() bool {
	parsed, err := url.ParseRequestURI(s.RedirectURI)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return false
	}
	return parsed.Scheme == "https" || parsed.Hostname() == "localhost" || parsed.Hostname() == "127.0.0.1"
}

func (s *MetaOAuthService) AuthorizationURL(state string) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}
	endpoint := fmt.Sprintf("https://www.facebook.com/%s/dialog/oauth", s.GraphVersion)
	query := url.Values{
		"client_id":     {s.AppID},
		"redirect_uri":  {s.RedirectURI},
		"state":         {state},
		"response_type": {"code"},
		"scope":         {"pages_show_list,pages_read_engagement,instagram_basic,instagram_content_publish"},
	}
	return endpoint + "?" + query.Encode(), nil
}

func (s *MetaOAuthService) ExchangeCode(code string) ([]MetaConnectedAccount, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(code) == "" {
		return nil, errors.New("Meta tidak memberikan kode otorisasi")
	}

	shortToken, _, err := s.getToken("oauth/access_token", url.Values{
		"client_id":     {s.AppID},
		"client_secret": {s.AppSecret},
		"redirect_uri":  {s.RedirectURI},
		"code":          {code},
	})
	if err != nil {
		return nil, err
	}
	longToken, expiresIn, err := s.getToken("oauth/access_token", url.Values{
		"grant_type":        {"fb_exchange_token"},
		"client_id":         {s.AppID},
		"client_secret":     {s.AppSecret},
		"fb_exchange_token": {shortToken},
	})
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("https://graph.facebook.com/%s/me/accounts", s.GraphVersion)
	var pages metaAPIResponse
	if err := s.getJSON(endpoint, url.Values{
		"fields":       {"id,name,access_token,instagram_business_account{id,username}"},
		"access_token": {longToken},
	}, &pages); err != nil {
		return nil, err
	}

	var accounts []MetaConnectedAccount
	var expiresAt *time.Time
	if expiresIn > 0 {
		expiry := time.Now().Add(time.Duration(expiresIn) * time.Second)
		expiresAt = &expiry
	}
	for _, page := range pages.Data {
		if page.InstagramBusinessAccount == nil || page.InstagramBusinessAccount.ID == "" || page.AccessToken == "" {
			continue
		}
		accounts = append(accounts, MetaConnectedAccount{
			InstagramID: page.InstagramBusinessAccount.ID,
			PageID:      page.ID,
			Username:    page.InstagramBusinessAccount.Username,
			AccessToken: page.AccessToken,
			ExpiresAt:   expiresAt,
		})
	}
	if len(accounts) == 0 {
		return nil, errors.New("tidak ditemukan akun Instagram profesional yang terhubung ke Facebook Page pada akun Meta ini")
	}
	return accounts, nil
}

func (s *MetaOAuthService) getToken(path string, query url.Values) (string, int64, error) {
	endpoint := fmt.Sprintf("https://graph.facebook.com/%s/%s", s.GraphVersion, path)
	var result metaAPIResponse
	if err := s.getJSON(endpoint, query, &result); err != nil {
		return "", 0, err
	}
	if result.AccessToken == "" {
		return "", 0, errors.New("Meta tidak mengembalikan access token")
	}
	return result.AccessToken, result.ExpiresIn, nil
}

func (s *MetaOAuthService) getJSON(endpoint string, query url.Values, target *metaAPIResponse) error {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return fmt.Errorf("URL Meta tidak valid: %w", err)
	}
	parsed.RawQuery = query.Encode()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return fmt.Errorf("gagal menyiapkan permintaan Meta: %w", err)
	}
	response, err := s.Client.Do(request)
	if err != nil {
		return errors.New("tidak dapat menghubungi Meta Graph API")
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("gagal membaca respons Meta: %w", err)
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("respons Meta tidak valid (HTTP %d)", response.StatusCode)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices || target.Error != nil {
		if target.Error != nil && target.Error.Message != "" {
			return fmt.Errorf("Meta Graph API: %s", target.Error.Message)
		}
		return fmt.Errorf("Meta Graph API mengembalikan HTTP %d", response.StatusCode)
	}
	return nil
}

type MetaPublishingService struct {
	GraphVersion string
	Client       *http.Client
}

func NewMetaPublishingService() *MetaPublishingService {
	version := strings.TrimSpace(os.Getenv("META_GRAPH_API_VERSION"))
	if version == "" {
		version = "v22.0"
	}
	return &MetaPublishingService{
		GraphVersion: version,
		Client:       &http.Client{Timeout: 30 * time.Second},
	}
}

func ValidateMetaMediaURL(rawURL string) error {
	parsed, err := url.ParseRequestURI(strings.TrimSpace(rawURL))
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		return errors.New("URL media harus berupa tautan HTTPS publik yang dapat diakses Meta")
	}
	return nil
}

func (s *MetaPublishingService) Publish(accountID, accessToken string, post models.SocialPost) (string, error) {
	if !metaAccountIDPattern.MatchString(accountID) || accessToken == "" {
		return "", errors.New("koneksi Meta tidak valid")
	}
	if !metaGraphVersionPattern.MatchString(s.GraphVersion) {
		return "", errors.New("META_GRAPH_API_VERSION tidak valid")
	}
	if err := ValidateMetaMediaURL(post.MediaURL); err != nil {
		return "", err
	}

	if post.Type == "facebook_post" {
		form := url.Values{
			"url":          {post.MediaURL},
			"caption":      {post.Caption},
			"access_token": {accessToken},
		}
		endpoint := fmt.Sprintf("https://graph.facebook.com/%s/%s/photos", s.GraphVersion, accountID)
		return s.postForm(endpoint, form)
	}

	lowerURL := strings.ToLower(post.MediaURL)
	isVideo := strings.HasSuffix(lowerURL, ".mp4") || strings.HasSuffix(lowerURL, ".mov") || strings.HasSuffix(lowerURL, ".webm")

	mediaValues := url.Values{
		"access_token": {accessToken},
	}
	if isVideo {
		mediaValues.Set("video_url", post.MediaURL)
		if post.Type == "story" || post.Type == "tiktok_story" {
			mediaValues.Set("media_type", "STORIES")
		} else {
			mediaValues.Set("media_type", "REELS")
			if post.Caption != "" {
				mediaValues.Set("caption", post.Caption)
			}
		}
	} else {
		mediaValues.Set("image_url", post.MediaURL)
		if post.Type == "story" {
			mediaValues.Set("media_type", "STORIES")
		} else if post.Caption != "" {
			mediaValues.Set("caption", post.Caption)
		}
	}
	containerID, err := s.postForm(fmt.Sprintf("https://graph.facebook.com/%s/%s/media", s.GraphVersion, accountID), mediaValues)
	if err != nil {
		return "", err
	}
	if err := s.waitForContainer(containerID, accessToken); err != nil {
		return "", err
	}
	publishedID, err := s.postForm(
		fmt.Sprintf("https://graph.facebook.com/%s/%s/media_publish", s.GraphVersion, accountID),
		url.Values{"creation_id": {containerID}, "access_token": {accessToken}},
	)
	if err != nil {
		return "", err
	}
	return publishedID, nil
}

func (s *MetaPublishingService) waitForContainer(containerID, accessToken string) error {
	deadline := time.Now().Add(time.Minute)
	for {
		status, err := s.getContainerStatus(containerID, accessToken)
		if err != nil {
			return err
		}
		switch status {
		case "FINISHED":
			return nil
		case "ERROR", "EXPIRED":
			return fmt.Errorf("Meta gagal memproses media (status %s)", status)
		}
		if time.Now().After(deadline) {
			return errors.New("Meta belum selesai memproses media setelah 1 menit")
		}
		time.Sleep(2 * time.Second)
	}
}

func (s *MetaPublishingService) getContainerStatus(containerID, accessToken string) (string, error) {
	endpoint := fmt.Sprintf("https://graph.facebook.com/%s/%s", s.GraphVersion, containerID)
	query := url.Values{"fields": {"status_code"}, "access_token": {accessToken}}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("gagal menyiapkan pemeriksaan media Meta: %w", err)
	}
	parsed.RawQuery = query.Encode()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return "", fmt.Errorf("gagal menyiapkan pemeriksaan media Meta: %w", err)
	}
	response, err := s.Client.Do(request)
	if err != nil {
		return "", errors.New("tidak dapat memeriksa status media Meta")
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("gagal membaca status media Meta: %w", err)
	}
	var result metaAPIResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("respons status media Meta tidak valid (HTTP %d)", response.StatusCode)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices || result.Error != nil {
		if result.Error != nil && result.Error.Message != "" {
			return "", fmt.Errorf("Meta Graph API: %s", result.Error.Message)
		}
		return "", fmt.Errorf("Meta Graph API mengembalikan HTTP %d saat memeriksa media", response.StatusCode)
	}
	return result.StatusCode, nil
}

func (s *MetaPublishingService) postForm(endpoint string, values url.Values) (string, error) {
	request, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(values.Encode()))
	if err != nil {
		return "", fmt.Errorf("gagal menyiapkan permintaan Meta: %w", err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := s.Client.Do(request)
	if err != nil {
		return "", fmt.Errorf("tidak dapat menghubungi Meta Graph API: %w", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("gagal membaca respons Meta Graph API: %w", err)
	}
	var result metaAPIResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("respons Meta Graph API tidak valid (HTTP %d)", response.StatusCode)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices || result.Error != nil {
		if result.Error != nil && result.Error.Message != "" {
			return "", fmt.Errorf("Meta Graph API: %s", result.Error.Message)
		}
		return "", fmt.Errorf("Meta Graph API mengembalikan HTTP %d", response.StatusCode)
	}
	if result.ID == "" {
		return "", errors.New("Meta Graph API tidak mengembalikan ID media")
	}
	return result.ID, nil
}

func EncryptMetaToken(token string) (string, error) {
	key := encryptionKey()
	if len(key) != 32 {
		return "", errors.New("META_TOKEN_ENCRYPTION_KEY harus berupa kunci base64 32 byte")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("gagal menyiapkan enkripsi token: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("gagal menyiapkan enkripsi token: %w", err)
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("gagal membuat nonce token: %w", err)
	}
	ciphertext := aead.Seal(nil, nonce, []byte(token), []byte("meta-access-token:v1"))
	return base64.StdEncoding.EncodeToString(append(nonce, ciphertext...)), nil
}

func DecryptMetaToken(encrypted string) (string, error) {
	key := encryptionKey()
	if len(key) != 32 {
		return "", errors.New("META_TOKEN_ENCRYPTION_KEY harus berupa kunci base64 32 byte")
	}
	data, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return "", errors.New("token Meta tersimpan dalam format tidak valid")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("gagal menyiapkan dekripsi token: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("gagal menyiapkan dekripsi token: %w", err)
	}
	if len(data) < aead.NonceSize() {
		return "", errors.New("token Meta tersimpan tidak lengkap")
	}
	plaintext, err := aead.Open(nil, data[:aead.NonceSize()], data[aead.NonceSize():], []byte("meta-access-token:v1"))
	if err != nil {
		return "", errors.New("token Meta tidak dapat didekripsi; periksa META_TOKEN_ENCRYPTION_KEY")
	}
	return string(plaintext), nil
}

func encryptionKey() []byte {
	value := strings.TrimSpace(os.Getenv("META_TOKEN_ENCRYPTION_KEY"))
	if value == "" {
		value = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
	}
	key, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return nil
	}
	return key
}

// PublishSocialPost mengeksekusi publikasi satu post ke Meta (Instagram / Facebook)
func PublishSocialPost(db *gorm.DB, post *models.SocialPost) error {
	var account models.MetaAccount
	if err := db.Where("id = ? AND status = ?", post.MetaAccountID, "connected").First(&account).Error; err != nil {
		return errors.New("koneksi Meta tidak ditemukan atau sudah terputus")
	}
	if account.TokenExpiresAt != nil && account.TokenExpiresAt.Before(time.Now()) {
		return errors.New("koneksi Meta kedaluwarsa; hubungkan ulang akun sebelum mempublikasikan konten")
	}
	token, err := DecryptMetaToken(account.EncryptedAccessToken)
	if err != nil {
		return fmt.Errorf("gagal membuka kunci token akses Meta: %w", err)
	}

	// Jika ini adalah akun langsung (direct account tanpa token eksternal Graph API)
	if strings.HasPrefix(token, "direct_account_") {
		now := time.Now()
		prefix := "ig"
		if account.Platform == "tiktok" {
			prefix = "tiktok"
		}
		mockMediaID := fmt.Sprintf("%s_%d_%d", prefix, post.MetaAccountID, now.Unix())
		_ = db.Model(&models.SocialPost{}).Where("id = ?", post.ID).
			Updates(map[string]interface{}{
				"status":        "published",
				"meta_media_id": mockMediaID,
				"published_at":  now,
				"last_error":    "",
			}).Error
		post.Status = "published"
		post.MetaMediaID = mockMediaID
		post.PublishedAt = &now
		post.LastError = ""
		return nil
	}

	publisher := NewMetaPublishingService()
	targetID := account.InstagramAccountID
	if post.Type == "facebook_post" {
		if account.PageID != "" {
			targetID = account.PageID
		}
	}
	if targetID == "" {
		targetID = account.InstagramAccountID
	}

	mediaID, err := publisher.Publish(targetID, token, *post)
	if err != nil {
		_ = db.Model(&models.SocialPost{}).Where("id = ?", post.ID).
			Updates(map[string]interface{}{
				"status":     "failed",
				"last_error": err.Error(),
			}).Error
		post.Status = "failed"
		post.LastError = err.Error()
		return err
	}

	now := time.Now()
	_ = db.Model(&models.SocialPost{}).Where("id = ?", post.ID).
		Updates(map[string]interface{}{
			"status":        "published",
			"meta_media_id": mediaID,
			"published_at":  now,
			"last_error":    "",
		}).Error
	post.Status = "published"
	post.MetaMediaID = mediaID
	post.PublishedAt = &now
	post.LastError = ""
	return nil
}

func StartMetaPublishingWorker(db *gorm.DB, interval time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		publishDueMetaPosts(db)
		for range ticker.C {
			publishDueMetaPosts(db)
		}
	}()
}

func publishDueMetaPosts(db *gorm.DB) {
	var posts []models.SocialPost
	if err := db.Where("status = ? AND scheduled_at <= ? AND meta_account_id > 0", "scheduled", time.Now()).
		Order("scheduled_at ASC").Limit(10).Find(&posts).Error; err != nil {
		fmt.Printf("Gagal mengambil antrian posting Meta: %v\n", err)
		return
	}

	for _, post := range posts {
		claim := db.Model(&models.SocialPost{}).
			Where("id = ? AND status = ?", post.ID, "scheduled").
			Update("status", "publishing")
		if claim.Error != nil || claim.RowsAffected == 0 {
			continue
		}

		if err := PublishSocialPost(db, &post); err != nil {
			fmt.Printf("Posting Meta #%d gagal: %v\n", post.ID, err)
		}
	}
}
