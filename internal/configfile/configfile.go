package configfile

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ParseError represents a malformed line in a config file.
type ParseError struct {
	Path    string
	Line    int
	Content string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("malformed config line in %s:%d: %q", e.Path, e.Line, e.Content)
}

// knownKeys is the set of valid config file property keys.
var knownKeys = map[string]bool{
	"host":                          true,
	"port":                          true,
	"ssl":                           true,
	"insecure":                      true,
	"catalog":                       true,
	"schema":                        true,
	"user":                          true,
	"password":                      true,
	"format":                        true,
	"timeout":                       true,
	"auth.type":                     true,
	"oauth2.client-id":              true,
	"oauth2.scopes":                 true,
	"oauth2.authorization-server-url": true,
}

// expandTrinoVars expands ${VAR} references in a string, but only allows
// TRINO_* prefixed environment variables. Non-TRINO variables produce a
// warning and are left unexpanded.
func expandTrinoVars(s string) string {
	return os.Expand(s, func(key string) string {
		if strings.HasPrefix(key, "TRINO_") {
			return os.Getenv(key)
		}
		fmt.Fprintf(os.Stderr, "Warning: config file references unsupported variable ${%s}; only TRINO_* variables are allowed\n", key)
		return "${" + key + "}"
	})
}

// ParseFile reads a key=value properties file and returns the parsed properties.
// It skips blank lines and lines starting with # (comments).
// Returns ParseError for malformed lines (no = sign).
func ParseFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read config file %s: %w", path, err)
	}
	defer f.Close()

	props := make(map[string]string)
	scanner := bufio.NewScanner(f)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Skip blank lines
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// Skip comments
		if strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Must contain = sign
		if !strings.Contains(trimmed, "=") {
			return nil, &ParseError{Path: path, Line: lineNum, Content: trimmed}
		}

		// Split on first =
		parts := strings.SplitN(trimmed, "=", 2)
		key := strings.TrimSpace(parts[0])
		value := expandTrinoVars(strings.TrimSpace(parts[1]))

		// Skip empty values (treated as unset)
		if value == "" {
			continue
		}

		props[key] = value
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading config file %s: %w", path, err)
	}

	return props, nil
}

// ValidateKeys checks each property key against known keys and prints warnings
// for unrecognized keys. It returns the validated map unchanged.
func ValidateKeys(props map[string]string) map[string]string {
	for key := range props {
		if !knownKeys[key] {
			if key == "query" {
				fmt.Fprintf(os.Stderr, "Warning: config key %q is not supported — queries must be provided via --query flag or stdin\n", key)
			} else {
				fmt.Fprintf(os.Stderr, "Warning: unrecognized config key %q\n", key)
			}
		}
	}
	return props
}
