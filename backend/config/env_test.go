package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnv(t *testing.T) {
	tempDir := t.TempDir()
	envPath := filepath.Join(tempDir, ".env")
	content := "TEST_KEY_ONE=hello_world\n# comment\nTEST_KEY_TWO=\"quoted_value\"\n"
	if err := os.WriteFile(envPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp env file: %v", err)
	}

	_ = os.Unsetenv("TEST_KEY_ONE")
	_ = os.Unsetenv("TEST_KEY_TWO")

	LoadEnv(envPath)

	if got := os.Getenv("TEST_KEY_ONE"); got != "hello_world" {
		t.Errorf("TEST_KEY_ONE = %q, want 'hello_world'", got)
	}
	if got := os.Getenv("TEST_KEY_TWO"); got != "quoted_value" {
		t.Errorf("TEST_KEY_TWO = %q, want 'quoted_value'", got)
	}
}

