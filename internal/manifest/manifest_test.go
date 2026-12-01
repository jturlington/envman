package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "env-manifest.yml")
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatalf("writing temp manifest: %v", err)
	}
	return p
}

func TestParseOrderedAreas(t *testing.T) {
	p := writeTemp(t, `
# Grouped by area with intermingled secrets and variables
Area1:
  - variable: APP_ENV
  - secret: DATABASE_PASSWORD

Area2:
  - variable: LOG_LEVEL
  - secret: API_KEY
`)

	m, err := Parse(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m.Sections) != 2 || m.SecretCount != 2 || m.VariableCount != 2 {
		t.Fatalf("unexpected manifest summary: sections=%d secrets=%d vars=%d",
			len(m.Sections), m.SecretCount, m.VariableCount)
	}
	if m.Sections[0].Name != "Area1" ||
		m.Sections[0].Entries[0] != (Entry{Key: "APP_ENV", Type: EntryVariable}) ||
		m.Sections[0].Entries[1] != (Entry{Key: "DATABASE_PASSWORD", Type: EntrySecret}) {
		t.Fatalf("unexpected Area1 entries: %+v", m.Sections[0])
	}
	if m.Sections[1].Name != "Area2" ||
		m.Sections[1].Entries[0] != (Entry{Key: "LOG_LEVEL", Type: EntryVariable}) ||
		m.Sections[1].Entries[1] != (Entry{Key: "API_KEY", Type: EntrySecret}) {
		t.Fatalf("unexpected Area2 entries: %+v", m.Sections[1])
	}
}

func TestParseShorthandAndMixed(t *testing.T) {
	p := writeTemp(t, `
secrets:
  - DB_PASSWORD
  - API_KEY_2

variables:
  - APP_ENV
  - PORT

Custom Area:
  - variable: FEATURE_FLAG
  - secret: WEBHOOK_SECRET
`)

	m, err := Parse(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m.Sections) != 3 || m.SecretCount != 3 || m.VariableCount != 3 {
		t.Fatalf("unexpected manifest summary: %+v", m)
	}
	if m.Sections[0].Name != "Secrets" || m.Sections[1].Name != "Variables" || m.Sections[2].Name != "Custom Area" {
		t.Fatalf("unexpected section names: %+v", m.Sections)
	}
}

func TestParseRejectsInvalid(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		{"leaked value with =", "Area1:\n  - secret: DB_PASS=secret\n"},
		{"leaked value in shorthand", "secrets:\n  - DB_PASS=123\n"},
		{"lowercase key", "Area1:\n  - secret: db_pass\n"},
		{"key starting with digit", "Area1:\n  - variable: 1_APP\n"},
		{"key with hyphen", "Area1:\n  - variable: APP-ENV\n"},
		{"missing type tag in custom section", "Area1:\n  - DB_PASS\n"},
		{"unknown type tag", "Area1:\n  - token: DB_PASS\n"},
		{"item outside section", "- secret: ORPHAN_KEY\n"},
		{"duplicate key in same section", "Area1:\n  - secret: API_KEY\n  - secret: API_KEY\n"},
		{"duplicate key across sections", "Area1:\n  - secret: API_KEY\nArea2:\n  - variable: API_KEY\n"},
		{"duplicate section", "Area1:\n  - secret: A\nArea1:\n  - variable: B\n"},
		{"empty section header", ":\n  - secret: A\n"},
		{"double colon section header", "Area:Sub:\n  - secret: A\n"},
		{"arbitrary string", "Area1:\n  hello world\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := writeTemp(t, tc.content)
			if _, err := Parse(p); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
