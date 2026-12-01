package ci

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"envman/internal/manifest"
)

// Validate verifies that all manifest keys exist in SECRETS_JSON/VARS_JSON
// when provided, or directly in the process environment otherwise.
func Validate(m *manifest.Manifest) error {
	secretsMap, useSecretsJSON, err := parseEnvJSON("SECRETS_JSON")
	if err != nil {
		return err
	}
	varsMap, useVarsJSON, err := parseEnvJSON("VARS_JSON")
	if err != nil {
		return err
	}

	missing := 0
	for _, sec := range m.Sections {
		for _, entry := range sec.Entries {
			var ok bool
			if entry.Type == manifest.EntrySecret {
				if useSecretsJSON {
					ok = hasNonEmptyValue(secretsMap, entry.Key)
				} else {
					ok = hasProcessEnv(entry.Key)
				}
				if !ok {
					fmt.Printf("::error::Missing required secret: %s\n", entry.Key)
					missing++
				}
			} else {
				if useVarsJSON {
					ok = hasNonEmptyValue(varsMap, entry.Key)
				} else {
					ok = hasProcessEnv(entry.Key)
				}
				if !ok {
					fmt.Printf("::error::Missing required variable: %s\n", entry.Key)
					missing++
				}
			}
		}
	}

	if missing > 0 {
		return fmt.Errorf("CI validation failed: %d missing environment value(s)", missing)
	}

	fmt.Printf("CI validation passed (%d secrets, %d variables verified).\n",
		m.SecretCount, m.VariableCount)
	return nil
}

func parseEnvJSON(envName string) (map[string]any, bool, error) {
	raw, exists := os.LookupEnv(envName)
	if !exists || strings.TrimSpace(raw) == "" {
		return nil, false, nil
	}

	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil, true, fmt.Errorf("parsing %s as JSON object: %w", envName, err)
	}
	if parsed == nil {
		return map[string]any{}, true, nil
	}
	return parsed, true, nil
}

func hasProcessEnv(key string) bool {
	val, ok := os.LookupEnv(key)
	return ok && strings.TrimSpace(val) != ""
}

func hasNonEmptyValue(m map[string]any, key string) bool {
	val, ok := m[key]
	if !ok || val == nil {
		return false
	}
	if s, isStr := val.(string); isStr {
		return strings.TrimSpace(s) != ""
	}
	return true
}
