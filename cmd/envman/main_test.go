package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCLIFlags(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "env-manifest.yml")
	if err := os.WriteFile(manifestPath, []byte("App:\n  - variable: APP_ENV\n"), 0600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		args []string
	}{
		{"no action flag", []string{"-m", manifestPath}},
		{"mutually exclusive generate and sync", []string{"-m", manifestPath, "--generate", "--sync"}},
		{"mutually exclusive ci and check", []string{"-m", manifestPath, "--ci", "--check-manifest"}},
		{"unexpected positional args", []string{"-m", manifestPath, "--check-manifest", "extra"}},
		{"missing manifest file", []string{"-m", filepath.Join(dir, "nope.yml"), "--check-manifest"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := run(tc.args); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	if err := run([]string{"--manifest", manifestPath, "--check-manifest"}); err != nil {
		t.Fatalf("expected --manifest --check-manifest to succeed, got: %v", err)
	}
}
