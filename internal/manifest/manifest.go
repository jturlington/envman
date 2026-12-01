package manifest

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var keyRegex = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

type EntryType int

const (
	EntrySecret EntryType = iota
	EntryVariable
)

type Entry struct {
	Key  string
	Type EntryType
}

type Section struct {
	Name    string
	Entries []Entry
}

type Manifest struct {
	Sections      []Section
	SecretCount   int
	VariableCount int
}

// Parse strictly parses env-manifest.yml line-by-line using bufio.Scanner.
// It supports both custom ordered sections with typed items:
//
//	Area1:
//	  - variable: APP_ENV
//	  - secret: DATABASE_PASSWORD
//
// and shorthand top-level "secrets:" / "variables:" sections with untagged "- KEY" items.
func Parse(path string) (*Manifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening manifest %q: %w", path, err)
	}
	defer f.Close()

	m := &Manifest{}
	seenKeys := make(map[string]struct{})
	seenSections := make(map[string]struct{})

	var (
		currentIdx       = -1
		currentShorthand string
	)

	scanner := bufio.NewScanner(f)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		trimmed := strings.TrimSpace(scanner.Text())

		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		if strings.ContainsRune(trimmed, '=') {
			return nil, fmt.Errorf("%s:%d: '=' is forbidden in manifest (possible leaked value)", path, lineNum)
		}

		if strings.HasPrefix(trimmed, "- ") {
			if currentIdx < 0 {
				return nil, fmt.Errorf("%s:%d: list item found outside of any section: %q", path, lineNum, trimmed)
			}

			item := strings.TrimSpace(trimmed[2:])
			var (
				entryType EntryType
				key       string
			)

			if tag, rest, hasColon := strings.Cut(item, ":"); hasColon {
				tag = strings.TrimSpace(tag)
				key = strings.TrimSpace(rest)
				switch tag {
				case "secret":
					entryType = EntrySecret
				case "variable":
					entryType = EntryVariable
				default:
					return nil, fmt.Errorf("%s:%d: unknown entry type %q (expected 'secret:' or 'variable:')", path, lineNum, tag)
				}
			} else if currentShorthand == "secrets" {
				entryType = EntrySecret
				key = item
			} else if currentShorthand == "variables" {
				entryType = EntryVariable
				key = item
			} else {
				return nil, fmt.Errorf("%s:%d: entry in section %q must specify 'secret: KEY' or 'variable: KEY': %q",
					path, lineNum, m.Sections[currentIdx].Name, trimmed)
			}

			if !keyRegex.MatchString(key) {
				return nil, fmt.Errorf("%s:%d: invalid key %q (must match %s)", path, lineNum, key, keyRegex.String())
			}
			if _, dup := seenKeys[key]; dup {
				return nil, fmt.Errorf("%s:%d: duplicate key %q", path, lineNum, key)
			}
			seenKeys[key] = struct{}{}

			m.Sections[currentIdx].Entries = append(m.Sections[currentIdx].Entries, Entry{
				Key:  key,
				Type: entryType,
			})
			if entryType == EntrySecret {
				m.SecretCount++
			} else {
				m.VariableCount++
			}
			continue
		}

		if strings.HasSuffix(trimmed, ":") {
			rawName := strings.TrimSpace(strings.TrimSuffix(trimmed, ":"))
			if rawName == "" || strings.ContainsRune(rawName, ':') {
				return nil, fmt.Errorf("%s:%d: invalid section header: %q", path, lineNum, trimmed)
			}

			displayName := rawName
			shorthand := ""
			if rawName == "secrets" {
				displayName = "Secrets"
				shorthand = "secrets"
			} else if rawName == "variables" {
				displayName = "Variables"
				shorthand = "variables"
			}

			if _, dup := seenSections[displayName]; dup {
				return nil, fmt.Errorf("%s:%d: duplicate section %q", path, lineNum, rawName)
			}
			seenSections[displayName] = struct{}{}

			m.Sections = append(m.Sections, Section{Name: displayName})
			currentIdx = len(m.Sections) - 1
			currentShorthand = shorthand
			continue
		}

		return nil, fmt.Errorf("%s:%d: invalid syntax: %q", path, lineNum, trimmed)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading manifest %q: %w", path, err)
	}

	return m, nil
}
