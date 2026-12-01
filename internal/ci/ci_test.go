package ci

import (
	"os"
	"path/filepath"
	"testing"

	"envman/internal/manifest"
)

func parseTempManifest(t *testing.T, content string) *manifest.Manifest {
	t.Helper()
	p := filepath.Join(t.TempDir(), "env-manifest.yml")
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	m, err := manifest.Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestValidate(t *testing.T) {
	m := parseTempManifest(t, `
Area1:
  - variable: APP_ENV
  - variable: PORT
  - secret: API_KEY
`)

	t.Run("json mode pass with string and non-string values", func(t *testing.T) {
		t.Setenv("SECRETS_JSON", `{"API_KEY":"abc123"}`)
		t.Setenv("VARS_JSON", `{"APP_ENV":"production","PORT":8080}`)
		if err := Validate(m); err != nil {
			t.Fatalf("expected CI validation to pass, got: %v", err)
		}
	})

	t.Run("json mode missing secret", func(t *testing.T) {
		t.Setenv("SECRETS_JSON", `{}`)
		t.Setenv("VARS_JSON", `{"APP_ENV":"production","PORT":"8080"}`)
		if err := Validate(m); err == nil {
			t.Fatalf("expected CI validation to fail when secret is missing")
		}
	})

	t.Run("json mode rejects null or blank string values", func(t *testing.T) {
		t.Setenv("SECRETS_JSON", `{"API_KEY":"   "}`)
		t.Setenv("VARS_JSON", `{"APP_ENV":null,"PORT":"8080"}`)
		if err := Validate(m); err == nil {
			t.Fatalf("expected CI validation to fail for blank/null values")
		}
	})

	t.Run("json mode rejects invalid JSON", func(t *testing.T) {
		t.Setenv("SECRETS_JSON", `{not-json`)
		t.Setenv("VARS_JSON", `{}`)
		if err := Validate(m); err == nil {
			t.Fatalf("expected error for malformed SECRETS_JSON")
		}
	})

	t.Run("process env fallback pass", func(t *testing.T) {
		t.Setenv("SECRETS_JSON", "")
		t.Setenv("VARS_JSON", "")
		t.Setenv("API_KEY", "abc123")
		t.Setenv("APP_ENV", "production")
		t.Setenv("PORT", "8080")
		if err := Validate(m); err != nil {
			t.Fatalf("expected process env fallback to pass, got: %v", err)
		}
	})

	t.Run("process env fallback missing var", func(t *testing.T) {
		t.Setenv("SECRETS_JSON", "")
		t.Setenv("VARS_JSON", "")
		t.Setenv("API_KEY", "abc123")
		t.Setenv("APP_ENV", "   ")
		t.Setenv("PORT", "8080")
		if err := Validate(m); err == nil {
			t.Fatalf("expected process env fallback to fail when variable is blank")
		}
	})

	t.Run("mixed mode json secrets with process env vars", func(t *testing.T) {
		t.Setenv("SECRETS_JSON", `{"API_KEY":"abc123"}`)
		t.Setenv("VARS_JSON", "")
		t.Setenv("APP_ENV", "staging")
		t.Setenv("PORT", "3000")
		if err := Validate(m); err != nil {
			t.Fatalf("expected mixed mode to pass, got: %v", err)
		}
	})
}
