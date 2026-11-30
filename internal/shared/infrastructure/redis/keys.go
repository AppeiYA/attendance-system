package redis

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

var (
	// ErrInvalidKey is returned for logical cache keys that could be confused
	// with a tenant prefix or that contain control characters.
	ErrInvalidKey = errors.New("redis: invalid cache key")

	// ErrInvalidPrefix is returned for a configured key prefix or a
	// prefix-deletion argument that contains control characters.
	ErrInvalidPrefix = errors.New("redis: invalid key prefix")
)

const keyDelimiter = ":"

var globEscaper = strings.NewReplacer(
	`\`, `\\`,
	`*`, `\*`,
	`?`, `\?`,
	`[`, `\[`,
	`]`, `\]`,
)

// validateKey checks a caller-supplied logical cache key. The delimiter is
// reserved for the tenant/version structure, so callers can never pass a key
// that changes the shape of a tenant key.
func validateKey(key string) error {
	if key == "" {
		return fmt.Errorf("%w: key is empty", ErrInvalidKey)
	}
	if strings.ContainsRune(key, rune(keyDelimiter[0])) {
		return fmt.Errorf("%w: key contains %q", ErrInvalidKey, keyDelimiter)
	}
	if hasControlRune(key) {
		return fmt.Errorf("%w: key contains a control character", ErrInvalidKey)
	}
	return nil
}

// validatePrefix allows an empty configured prefix and the ":" delimiter,
// but never control characters: a newline could be used to smuggle keys.
func validatePrefix(prefix string) error {
	if hasControlRune(prefix) {
		return fmt.Errorf("%w: contains a control character", ErrInvalidPrefix)
	}
	return nil
}

// validateDeletePrefix checks the prefix given to GlobalCache.DeleteByPrefix.
// Glob characters are allowed here because escapeGlob makes them literal.
func validateDeletePrefix(prefix string) error {
	if prefix == "" {
		return fmt.Errorf("%w: delete prefix is empty", ErrInvalidPrefix)
	}
	return validatePrefix(prefix)
}

func hasControlRune(value string) bool {
	return strings.IndexFunc(value, unicode.IsControl) >= 0
}

// escapeGlob makes every Redis glob metacharacter in a prefix literal, so a
// caller-written "*" cannot widen a scan to other keys.
func escapeGlob(prefix string) string {
	return globEscaper.Replace(prefix)
}
