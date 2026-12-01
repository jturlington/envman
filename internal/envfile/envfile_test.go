package envfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"envman/internal/manifest"
)

func writeTemp(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatalf("writing %s: %v", p, err)
	}
	return p
}

func parseTempManifest(t *testing.T, dir, content string) *manifest.Manifest {
	t.Helper()
	p := writeTemp(t, dir, "env-manifest.yml", content)
	m, err := manifest.Parse(p)
	if err != nil {
		t.Fatalf("parsing manifest: %v", err)
	}
	return m
}

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	m := parseTempManifest(t, dir, `
EmptySection:

Area1:
  - variable: APP_ENV
  - secret: DATABASE_PASSWORD

Area2:
  - variable: LOG_LEVEL
  - secret: API_KEY
`)
	envPath := filepath.Join(dir, ".env")

	if err := Generate(m, envPath); err != nil {
		t.Fatalf("generate failed: %v", err)
	}

	got, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	expected := "# --- Area1 ---\nAPP_ENV=\nDATABASE_PASSWORD=\n\n# --- Area2 ---\nLOG_LEVEL=\nAPI_KEY=\n"
	if string(got) != expected {
		t.Fatalf("unexpected generated .env:\ngot:\n%s\nwant:\n%s", string(got), expected)
	}

	// Modify .env and verify a second Generate aborts without overwriting.
	if err := os.WriteFile(envPath, []byte("APP_ENV=KEEP_ME\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Generate(m, envPath); err == nil {
		t.Fatalf("expected error when .env already exists")
	}
	after, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != "APP_ENV=KEEP_ME\n" {
		t.Fatalf("existing .env was modified by failed Generate: %q", string(after))
	}
}

func TestSync(t *testing.T) {
	t.Run("reorders sections and preserves complex values and moves unused to NotUsed", func(t *testing.T) {
		dir := t.TempDir()
		envPath := writeTemp(t, dir, ".env", strings.Join([]string{
			"# Old comment",
			"export API_KEY=abc==def=123",
			"LEGACY_ONE=old_val_1",
			`APP_NAME="My Cool App #1"`,
			"DB_URL=postgres://user:p@ss@localhost:5432/db?sslmode=require",
			"LEGACY_TWO=old_val_2",
			"EMPTY_VAL=",
		}, "\n"))

		m := parseTempManifest(t, dir, `
Database:
  - secret: DB_URL
  - variable: NEW_DB_PORT

App:
  - variable: APP_NAME
  - variable: EMPTY_VAL
  - secret: API_KEY
`)

		if err := Sync(m, envPath); err != nil {
			t.Fatalf("sync failed: %v", err)
		}

		got, err := os.ReadFile(envPath)
		if err != nil {
			t.Fatal(err)
		}
		want := strings.Join([]string{
			"# --- Database ---",
			"DB_URL=postgres://user:p@ss@localhost:5432/db?sslmode=require",
			"NEW_DB_PORT=",
			"",
			"# --- App ---",
			`APP_NAME="My Cool App #1"`,
			"EMPTY_VAL=",
			"API_KEY=abc==def=123",
			"",
			"# --- NotUsed ---",
			"LEGACY_ONE=old_val_1",
			"LEGACY_TWO=old_val_2",
			"",
		}, "\n")
		if string(got) != want {
			t.Fatalf("sync mismatch:\ngot:\n%s\nwant:\n%s", string(got), want)
		}

		// Second Sync should be idempotent.
		if err := Sync(m, envPath); err != nil {
			t.Fatalf("second sync failed: %v", err)
		}
		got2, err := os.ReadFile(envPath)
		if err != nil {
			t.Fatal(err)
		}
		if string(got2) != want {
			t.Fatalf("sync is not idempotent:\ngot:\n%s\nwant:\n%s", string(got2), want)
		}
	})

	t.Run("restoring key from NotUsed moves it back into its section with value intact", func(t *testing.T) {
		dir := t.TempDir()
		envPath := writeTemp(t, dir, ".env", strings.Join([]string{
			"# --- App ---",
			"APP_ENV=local",
			"",
			"# --- NotUsed ---",
			"RESTORED_KEY=preserved_secret_value",
			"",
		}, "\n"))

		m := parseTempManifest(t, dir, `
App:
  - variable: APP_ENV
  - secret: RESTORED_KEY
`)

		if err := Sync(m, envPath); err != nil {
			t.Fatalf("sync failed: %v", err)
		}

		got, err := os.ReadFile(envPath)
		if err != nil {
			t.Fatal(err)
		}
		want := "# --- App ---\nAPP_ENV=local\nRESTORED_KEY=preserved_secret_value\n"
		if string(got) != want {
			t.Fatalf("unexpected content after restoring key:\ngot:\n%s\nwant:\n%s", string(got), want)
		}
	})

	t.Run("duplicate keys in .env keep last value without duplicating lines", func(t *testing.T) {
		dir := t.TempDir()
		envPath := writeTemp(t, dir, ".env", "APP_ENV=first\nAPP_ENV=second\n")
		m := parseTempManifest(t, dir, "App:\n  - variable: APP_ENV\n")

		if err := Sync(m, envPath); err != nil {
			t.Fatalf("sync failed: %v", err)
		}
		got, err := os.ReadFile(envPath)
		if err != nil {
			t.Fatal(err)
		}
		want := "# --- App ---\nAPP_ENV=second\n"
		if string(got) != want {
			t.Fatalf("unexpected content:\ngot:\n%s\nwant:\n%s", string(got), want)
		}
	})

	t.Run("syncing an empty .env populates all manifest keys", func(t *testing.T) {
		dir := t.TempDir()
		envPath := writeTemp(t, dir, ".env", "")
		m := parseTempManifest(t, dir, "App:\n  - variable: APP_ENV\n  - secret: API_KEY\n")

		if err := Sync(m, envPath); err != nil {
			t.Fatalf("sync failed: %v", err)
		}
		got, err := os.ReadFile(envPath)
		if err != nil {
			t.Fatal(err)
		}
		want := "# --- App ---\nAPP_ENV=\nAPI_KEY=\n"
		if string(got) != want {
			t.Fatalf("unexpected content:\ngot:\n%s\nwant:\n%s", string(got), want)
		}
	})

	t.Run("sync fails if .env does not exist", func(t *testing.T) {
		dir := t.TempDir()
		m := parseTempManifest(t, dir, "App:\n  - variable: APP_ENV\n")
		if err := Sync(m, filepath.Join(dir, "missing.env")); err == nil {
			t.Fatalf("expected error when syncing non-existent .env")
		}
	})
}
