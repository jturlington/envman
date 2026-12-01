package envfile

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"envman/internal/manifest"
)

// Generate creates a new .env template file grouped by manifest sections in exact order,
// aborting if the target file already exists.
func Generate(m *manifest.Manifest, outputPath string) error {
	f, err := os.OpenFile(outputPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("target file %q already exists (use --sync to update it)", outputPath)
		}
		return fmt.Errorf("creating %q: %w", outputPath, err)
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	if err := writeSections(w, m, nil, nil); err != nil {
		return err
	}
	if err := w.Flush(); err != nil {
		return fmt.Errorf("writing %q: %w", outputPath, err)
	}

	fmt.Printf("Generated %q with %d secrets and %d variables across %d section(s).\n",
		outputPath, m.SecretCount, m.VariableCount, len(m.Sections))
	return nil
}

// Sync reorders an existing .env file to match the manifest's sections and order,
// preserving all existing values, adding newly added keys, and moving any keys not in
// the manifest into a "# --- NotUsed ---" section at the bottom.
func Sync(m *manifest.Manifest, outputPath string) error {
	existingValues, existingOrder, err := readExisting(outputPath)
	if err != nil {
		return err
	}

	manifestKeys := make(map[string]struct{}, m.SecretCount+m.VariableCount)
	added := 0
	for _, sec := range m.Sections {
		for _, entry := range sec.Entries {
			manifestKeys[entry.Key] = struct{}{}
			if _, ok := existingValues[entry.Key]; !ok {
				added++
			}
		}
	}

	var notUsed []string
	for _, k := range existingOrder {
		if _, inManifest := manifestKeys[k]; !inManifest {
			notUsed = append(notUsed, k)
		}
	}

	// Write to a temporary file in the same directory, then atomically replace outputPath.
	dir := filepath.Dir(outputPath)
	tmp, err := os.CreateTemp(dir, ".envman-sync-*")
	if err != nil {
		return fmt.Errorf("creating temp file for sync: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("setting permissions on temp file: %w", err)
	}

	w := bufio.NewWriter(tmp)
	if err := writeSections(w, m, existingValues, notUsed); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := w.Flush(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("writing synced %q: %w", outputPath, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("closing temp file: %w", err)
	}

	if err := os.Rename(tmpPath, outputPath); err != nil {
		return fmt.Errorf("replacing %q: %w", outputPath, err)
	}
	cleanup = false

	fmt.Printf("Synced %q: %d new key(s) added, %d unused key(s) moved to NotUsed.\n",
		outputPath, added, len(notUsed))
	return nil
}

func writeSections(w *bufio.Writer, m *manifest.Manifest, values map[string]string, notUsed []string) error {
	wroteSection := false

	for _, sec := range m.Sections {
		if len(sec.Entries) == 0 {
			continue
		}
		if wroteSection {
			if err := w.WriteByte('\n'); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "# --- %s ---\n", sec.Name); err != nil {
			return err
		}
		for _, entry := range sec.Entries {
			val := values[entry.Key]
			if _, err := fmt.Fprintf(w, "%s=%s\n", entry.Key, val); err != nil {
				return err
			}
		}
		wroteSection = true
	}

	if len(notUsed) > 0 {
		if wroteSection {
			if err := w.WriteByte('\n'); err != nil {
				return err
			}
		}
		if _, err := w.WriteString("# --- NotUsed ---\n"); err != nil {
			return err
		}
		for _, k := range notUsed {
			if _, err := fmt.Fprintf(w, "%s=%s\n", k, values[k]); err != nil {
				return err
			}
		}
	}

	return nil
}

func readExisting(path string) (map[string]string, []string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("opening %q: %w", path, err)
	}
	defer f.Close()

	values := make(map[string]string)
	var order []string
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		trimmed := strings.TrimSpace(scanner.Text())
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		trimmed = strings.TrimPrefix(trimmed, "export ")
		if k, v, ok := strings.Cut(trimmed, "="); ok {
			k = strings.TrimSpace(k)
			if k != "" {
				if _, seen := values[k]; !seen {
					order = append(order, k)
				}
				values[k] = v
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, fmt.Errorf("reading %q: %w", path, err)
	}

	return values, order, nil
}
