package services

import "testing"

func TestValidateMetaMediaURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{name: "public HTTPS URL", url: "https://cdn.example.com/image.jpg"},
		{name: "HTTP is rejected", url: "http://cdn.example.com/image.jpg", wantErr: true},
		{name: "missing host is rejected", url: "https:///image.jpg", wantErr: true},
		{name: "URL credentials are rejected", url: "https://user:pass@cdn.example.com/image.jpg", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateMetaMediaURL(test.url)
			if (err != nil) != test.wantErr {
				t.Fatalf("ValidateMetaMediaURL(%q) error = %v, wantErr %v", test.url, err, test.wantErr)
			}
		})
	}
}

func TestMetaPublishingServiceConfiguration(t *testing.T) {
	t.Setenv("META_APP_ID", "test-app-id")
	t.Setenv("META_APP_SECRET", "test-app-secret")
	t.Setenv("META_REDIRECT_URI", "https://example.com/creative/social/meta/callback")
	t.Setenv("META_TOKEN_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	t.Setenv("META_GRAPH_API_VERSION", "v22.0")

	service := NewMetaOAuthService()
	if err := service.Validate(); err != nil {
		t.Fatalf("valid configuration returned an error: %v", err)
	}
	if !service.Configured() {
		t.Fatal("valid configuration should be marked as configured")
	}

	service.RedirectURI = "javascript:alert(1)"
	if service.Configured() {
		t.Fatal("invalid redirect URI should not be marked as configured")
	}
	if err := service.Validate(); err == nil {
		t.Fatal("invalid redirect URI should return an error")
	}
}

func TestMetaTokenEncryptionRoundTrip(t *testing.T) {
	t.Setenv("META_TOKEN_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	encrypted, err := EncryptMetaToken("example-client-token")
	if err != nil {
		t.Fatalf("encrypt token: %v", err)
	}
	if encrypted == "example-client-token" {
		t.Fatal("token must not be stored in plaintext")
	}
	decrypted, err := DecryptMetaToken(encrypted)
	if err != nil {
		t.Fatalf("decrypt token: %v", err)
	}
	if decrypted != "example-client-token" {
		t.Fatalf("decrypted token = %q, want original token", decrypted)
	}
}
