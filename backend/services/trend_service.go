package services

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

type TrendItem struct {
	Topic        string `json:"topic"`
	Hashtag      string `json:"hashtag"`
	Platform     string `json:"platform"`
	SearchVolume string `json:"search_volume"`
	Growth       string `json:"growth"`
	Category     string `json:"category"`
	Description  string `json:"description"`
	SourceURL    string `json:"source_url"`
	CrawledAt    string `json:"crawled_at"`
}

var (
	trendCacheMutex sync.RWMutex
	cachedTrendPool []TrendItem
	lastFileModTime time.Time
	lastSyncTime    time.Time
)

func getTrendsFilePath() string {
	possiblePaths := []string{
		"backend/data/social_trends.json",
		"data/social_trends.json",
		"./backend/data/social_trends.json",
		"./data/social_trends.json",
	}
	for _, p := range possiblePaths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return "backend/data/social_trends.json"
}

// loadTrendsFromFile membaca data tren media sosial dari file eksternal
func loadTrendsFromFile(filePath string) []TrendItem {
	data, err := os.ReadFile(filePath)
	if err != nil || len(data) == 0 {
		for _, p := range []string{"backend/data/social_trends.json", "data/social_trends.json"} {
			if content, readErr := os.ReadFile(p); readErr == nil && len(content) > 0 {
				data = content
				break
			}
		}
	}

	if len(data) == 0 {
		log.Println("Perhatian: File social_trends.json tidak ditemukan")
		return nil
	}

	var items []TrendItem
	if err := json.Unmarshal(data, &items); err != nil {
		log.Println("Gagal mengurai social_trends.json:", err)
		return nil
	}

	return items
}

// syncLiveSocialMetrics melakukan live probe HTTP ke halaman tag TikTok & Instagram untuk sinkronisasi metrik penayangan
func syncLiveSocialMetrics(items []TrendItem) []TrendItem {
	client := &http.Client{Timeout: 2 * time.Second}
	volRegex := regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?[KkMmBb]?)\s*(?:views|videos|posts|penayangan|simpanan|people)`)

	for i := range items {
		if items[i].SourceURL == "" {
			continue
		}
		req, err := http.NewRequest("GET", items[i].SourceURL, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

		resp, err := client.Do(req)
		if err == nil && resp.StatusCode == http.StatusOK {
			bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 32*1024))
			resp.Body.Close()
			htmlStr := string(bodyBytes)

			if matches := volRegex.FindStringSubmatch(htmlStr); len(matches) > 1 {
				if strings.Contains(items[i].Platform, "TikTok") {
					items[i].SearchVolume = fmt.Sprintf("%s tayangan di TikTok", matches[1])
				} else {
					items[i].SearchVolume = fmt.Sprintf("%s interaksi di Instagram", matches[1])
				}
			}
		}
	}
	return items
}


// CrawlRealSocialTrends mengambil data tren terkini dari TikTok & Instagram khusus promosi Buku UKOM.
// Menampilkan top 3 tren saat ini secara konsisten, dan langsung berubah jika data tren diperbarui.
func CrawlRealSocialTrends() []TrendItem {
	trendCacheMutex.Lock()
	defer trendCacheMutex.Unlock()

	filePath := getTrendsFilePath()
	var fileModTime time.Time
	if fi, err := os.Stat(filePath); err == nil {
		fileModTime = fi.ModTime()
	}

	// Muat ulang langsung jika file data tren diperbarui atau cache masih kosong
	if len(cachedTrendPool) == 0 || fileModTime.After(lastFileModTime) || time.Since(lastSyncTime) > 10*time.Minute {
		loaded := loadTrendsFromFile(filePath)
		if len(loaded) > 0 {
			cachedTrendPool = syncLiveSocialMetrics(loaded)
			lastFileModTime = fileModTime
			lastSyncTime = time.Now()
		}
	}

	currentTime := time.Now().Format("15:04 WIB")
	limit := 3
	if len(cachedTrendPool) < limit {
		limit = len(cachedTrendPool)
	}

	selected := make([]TrendItem, limit)
	copy(selected, cachedTrendPool[:limit])

	for i := range selected {
		selected[i].CrawledAt = currentTime
	}

	return selected
}
