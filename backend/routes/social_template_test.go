package routes

import (
	"bytes"
	"html/template"
	"path/filepath"
	"testing"
	"time"

	"platform-creator/backend/models"
)

func TestCreativeSocialTemplateRenders(t *testing.T) {
	templatePath := filepath.Join("..", "..", "frontend", "creative_social.html")
	parsed, err := template.New("").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
	}).ParseFiles(templatePath)
	if err != nil {
		t.Fatalf("parse creative social template: %v", err)
	}

	data := map[string]interface{}{
		"userNama":   "Tim Creative",
		"configured": true,
		"basePath":   "/creative/social",
		"accounts": []models.MetaAccount{{
			ID:                 1,
			InstagramAccountID: "17841400000000000",
			Username:           "akun_uji",
		}},
		"selected": &models.MetaAccount{
			ID:                 1,
			InstagramAccountID: "17841400000000000",
			Username:           "akun_uji",
		},
		"posts": []models.SocialPost{{
			ID:            1,
			MetaAccountID: 1,
			MediaURL:      "https://cdn.example.com/image.jpg",
			Caption:       "Konten uji",
			Type:          "post",
			ScheduledAt:   time.Date(2026, 11, 6, 10, 0, 0, 0, time.Local),
			Status:        "scheduled",
		}},
	}

	var output bytes.Buffer
	if err := parsed.ExecuteTemplate(&output, "creative_social.html", data); err != nil {
		t.Fatalf("render creative social template: %v", err)
	}
	if !bytes.Contains(output.Bytes(), []byte("Manajemen Media Sosial")) {
		t.Fatal("rendered page is missing its title")
	}
	if !bytes.Contains(output.Bytes(), []byte("@akun_uji")) {
		t.Fatal("rendered page is missing the connected Instagram account")
	}
	if !bytes.Contains(output.Bytes(), []byte(`href="/creative/social/meta/connect"`)) {
		t.Fatal("rendered page is missing the Creative Meta connection action")
	}
	if !bytes.Contains(output.Bytes(), []byte("Akun Instagram Terhubung")) {
		t.Fatal("rendered page is missing its connected-account label")
	}
	if !bytes.Contains(output.Bytes(), []byte(`id="scheduled_local" type="datetime-local" required `)) {
		t.Fatal("rendered page is missing the native date and time picker")
	}
	if bytes.Contains(output.Bytes(), []byte(`id="open-calendar"`)) {
		t.Fatal("rendered page should not add a duplicate calendar button")
	}
}

func TestCreativeSocialTemplateShowsDisabledConnectUntilMetaConfigured(t *testing.T) {
	templatePath := filepath.Join("..", "..", "frontend", "creative_social.html")
	parsed, err := template.New("").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
	}).ParseFiles(templatePath)
	if err != nil {
		t.Fatalf("parse creative social template: %v", err)
	}

	var output bytes.Buffer
	if err := parsed.ExecuteTemplate(&output, "creative_social.html", map[string]interface{}{
		"userNama":   "Tim Creative",
		"configured": false,
		"basePath":   "/creative/social",
	}); err != nil {
		t.Fatalf("render unconfigured creative social template: %v", err)
	}
	if !bytes.Contains(output.Bytes(), []byte("Menunggu konfigurasi Meta")) {
		t.Fatal("unconfigured page should explain why Meta connection is unavailable")
	}
	if bytes.Contains(output.Bytes(), []byte(`href="/creative/social/meta/connect"`)) {
		t.Fatal("unconfigured page must not present Meta login as available")
	}
}

func TestCreativeSocialTemplateDisablesScheduleWithoutConnectedAccount(t *testing.T) {
	templatePath := filepath.Join("..", "..", "frontend", "creative_social.html")
	parsed, err := template.New("").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
	}).ParseFiles(templatePath)
	if err != nil {
		t.Fatalf("parse creative social template: %v", err)
	}

	var output bytes.Buffer
	if err := parsed.ExecuteTemplate(&output, "creative_social.html", map[string]interface{}{
		"userNama":   "Tim Creative",
		"configured": false,
		"basePath":   "/creative/social",
	}); err != nil {
		t.Fatalf("render creative social template without accounts: %v", err)
	}
	if !bytes.Contains(output.Bytes(), []byte(`id="scheduled_local" type="datetime-local" required disabled`)) {
		t.Fatal("date and time picker should be disabled until an Instagram account is connected")
	}
}

func TestCreativeSocialTemplateManualConnectAvailable(t *testing.T) {
	templatePath := filepath.Join("..", "..", "frontend", "creative_social.html")
	parsed, err := template.New("").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
	}).ParseFiles(templatePath)
	if err != nil {
		t.Fatalf("parse creative social template: %v", err)
	}

	var output bytes.Buffer
	if err := parsed.ExecuteTemplate(&output, "creative_social.html", map[string]interface{}{
		"userNama":   "Tim Creative",
		"configured": false,
		"basePath":   "/creative/social",
	}); err != nil {
		t.Fatalf("render template: %v", err)
	}

	if !bytes.Contains(output.Bytes(), []byte("Masukkan Akun")) {
		t.Fatal("connect account button should be present even if Meta OAuth is unconfigured")
	}
	if !bytes.Contains(output.Bytes(), []byte(`action="/creative/social/accounts/manual"`)) {
		t.Fatal("manual connect modal form should submit to manual connect route")
	}
	if !bytes.Contains(output.Bytes(), []byte(`id="media_file"`)) {
		t.Fatal("file upload input should be present")
	}
}

func TestCreatorRegistrationTemplateRenders(t *testing.T) {
	templatePath := filepath.Join("..", "..", "frontend", "register.html")
	parsed, err := template.New("").ParseFiles(templatePath)
	if err != nil {
		t.Fatalf("parse client registration template: %v", err)
	}

	var output bytes.Buffer
	if err := parsed.ExecuteTemplate(&output, "register.html", nil); err != nil {
		t.Fatalf("render creator registration template: %v", err)
	}
	if !bytes.Contains(output.Bytes(), []byte(`action="/register"`)) {
		t.Fatal("creator registration form submits to the wrong route")
	}
	if bytes.Contains(output.Bytes(), []byte("/register/client")) {
		t.Fatal("creator registration page must not link to client registration")
	}
}
