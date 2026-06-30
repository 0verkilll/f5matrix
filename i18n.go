// SPDX-License-Identifier: MIT
// Copyright (C) 2026 0verkilll

package f5matrix

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/0verkilll/i18n"
)

//go:embed locales/*.json
var embeddedLocales embed.FS

// TranslatorProvider allows optional translation support.
// This interface matches github.com/0verkilll/i18n.TranslatorProvider
// but is defined here to avoid a hard dependency on the i18n package.
//
// Packages using this pattern allow application developers to optionally
// provide translations without forcing the i18n package on all users.
//
// Example usage:
//
//	import "github.com/0verkilll/i18n"
//
//	translator, _ := i18n.New(
//	    i18n.WithFileSystemLoader("locales"),
//	    i18n.WithDefaultLocale("en-US"),
//	)
//	f5matrix.SetTranslator(translator)
//
// Now all f5matrix error messages will be translated according to the
// current locale setting in the translator.
type TranslatorProvider interface {
	// Translate looks up a translation key in the current locale.
	// If the key is not found, it tries the fallback chain.
	// Returns the key itself if not found in any locale.
	Translate(key string) string

	// TranslateWithArgs looks up a translation key and formats it with arguments.
	// Uses fmt.Sprintf formatting. If the key is not found, returns the key itself.
	TranslateWithArgs(key string, args ...interface{}) string

	// HasKey checks if a translation key exists in the current locale or fallback chain.
	HasKey(key string) bool

	// SetLocale changes the current locale for translation lookups.
	SetLocale(locale string)

	// GetLocale returns the current locale being used for translations.
	GetLocale() string
}

var (
	// globalTranslator holds the optional translator instance.
	// If nil, all translation functions return their English defaults.
	globalTranslator TranslatorProvider

	// translatorMu protects concurrent access to globalTranslator.
	translatorMu sync.RWMutex
)

// SetTranslator sets the global translator for this package.
// This allows the application to provide translations for error messages
// and other user-facing strings.
//
// Pass nil to disable translations and use English defaults.
//
// This function is thread-safe and can be called from multiple goroutines.
//
// Example:
//
//	translator, _ := i18n.New(
//	    i18n.WithFileSystemLoader("locales"),
//	    i18n.WithDefaultLocale("en-US"),
//	)
//	f5matrix.SetTranslator(translator)
func SetTranslator(translator TranslatorProvider) {
	translatorMu.Lock()
	defer translatorMu.Unlock()
	globalTranslator = translator
}

// GetTranslator returns the currently configured translator, or nil if none is set.
//
// This function is thread-safe and can be called from multiple goroutines.
func GetTranslator() TranslatorProvider {
	translatorMu.RLock()
	defer translatorMu.RUnlock()
	return globalTranslator
}

// DetectLocale automatically detects the system locale from environment variables.
//
// It checks the following environment variables in order:
//   - LC_ALL
//   - LC_MESSAGES
//   - LANG
//
// The detected locale is normalized to the format used by this package (e.g., "en-US").
// Common system formats like "en_US.UTF-8" are converted to "en-US".
//
// If the detected locale is not in the list of supported locales returned by
// GetSupportedLocales(), or if no locale can be detected, it falls back to "en-US".
//
// Example:
//
//	// Auto-detect and create translator
//	locale := f5matrix.DetectLocale()
//	translator, err := f5matrix.NewTranslator(locale)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	f5matrix.SetTranslator(translator)
//
// Returns:
//   - string: The detected locale code (e.g., "en-US", "es-ES") or "en-US" as fallback
func DetectLocale() string {
	// Check environment variables in priority order
	envVars := []string{"LC_ALL", "LC_MESSAGES", "LANG"}

	var rawLocale string
	for _, envVar := range envVars {
		if val := os.Getenv(envVar); val != "" && val != "C" && val != "POSIX" {
			rawLocale = val
			break
		}
	}

	// If no locale found, return default
	if rawLocale == "" {
		return "en-US"
	}

	// Normalize the locale format
	normalized := normalizeLocale(rawLocale)

	// Check if this locale is supported
	supported := GetSupportedLocales()
	for _, loc := range supported {
		if loc == normalized {
			return normalized
		}
	}

	// Try matching just the language part (e.g., "en" matches "en-US")
	langPart := strings.Split(normalized, "-")[0]
	for _, loc := range supported {
		if strings.HasPrefix(loc, langPart+"-") {
			return loc
		}
	}

	// Fallback to default
	return "en-US"
}

// normalizeLocale converts system locale formats to the package format.
// Examples:
//   - "en_US.UTF-8" -> "en-US"
//   - "es_ES" -> "es-ES"
//   - "fr_FR.utf8" -> "fr-FR"
//   - "de" -> "de"
func normalizeLocale(locale string) string {
	// Remove encoding suffix (e.g., ".UTF-8", ".utf8")
	if idx := strings.Index(locale, "."); idx != -1 {
		locale = locale[:idx]
	}

	// Remove any modifier (e.g., "@euro")
	if idx := strings.Index(locale, "@"); idx != -1 {
		locale = locale[:idx]
	}

	// Replace underscore with hyphen (en_US -> en-US)
	locale = strings.Replace(locale, "_", "-", 1)

	// Ensure proper casing: language lowercase, region uppercase
	parts := strings.Split(locale, "-")
	if len(parts) == 2 {
		return strings.ToLower(parts[0]) + "-" + strings.ToUpper(parts[1])
	}

	return strings.ToLower(locale)
}

// translate attempts to translate a key, falling back to the default English string.
//
// The key is prefixed with "f5matrix." to create a namespaced translation key.
// For example, "error.empty_code_word" becomes "f5matrix.error.empty_code_word".
//
// If no translator is configured or the key is not found, returns defaultValue.
func translate(key, defaultValue string) string {
	translatorMu.RLock()
	defer translatorMu.RUnlock()

	if globalTranslator == nil {
		return defaultValue
	}

	fullKey := "f5matrix." + key
	if globalTranslator.HasKey(fullKey) {
		return globalTranslator.Translate(fullKey)
	}

	return defaultValue
}

// translateWithArgs attempts to translate and format a key, falling back to default.
//
// The key is prefixed with "f5matrix." to create a namespaced translation key.
//
// If no translator is configured or the key is not found, formats defaultValue
// using fmt.Sprintf with the provided args.
func translateWithArgs(key, defaultValue string, args ...interface{}) string {
	translatorMu.RLock()
	defer translatorMu.RUnlock()

	if globalTranslator == nil {
		return fmt.Sprintf(defaultValue, args...)
	}

	fullKey := "f5matrix." + key
	if globalTranslator.HasKey(fullKey) {
		return globalTranslator.TranslateWithArgs(fullKey, args...)
	}

	return fmt.Sprintf(defaultValue, args...)
}

// embedFSLoader implements i18n.TranslationLoader for embed.FS.
type embedFSLoader struct {
	fs      embed.FS
	baseDir string
}

// Load retrieves translation data for the specified locale from embedded FS.
func (l *embedFSLoader) Load(locale string) ([]byte, error) {
	filename := fmt.Sprintf("%s/%s.json", l.baseDir, locale)
	data, err := fs.ReadFile(l.fs, filename)
	if err != nil {
		return nil, fmt.Errorf("failed to load locale %s: %w", locale, err)
	}
	return data, nil
}

// GetSupportedLocales returns the list of locales supported by this package.
//
// It reads the list of embedded locale files and returns their locale codes.
//
// The returned array is sorted alphabetically for consistency.
//
// If the embedded filesystem cannot be read (which should never happen in
// normal operation), this function returns a fallback array containing only
// "en-US" to ensure graceful degradation.
//
// Example:
//
//	locales := f5matrix.GetSupportedLocales()
//	fmt.Println(locales)
//	// Output: [en-US]
//
// Returns:
//   - []string: Sorted array of supported locale codes
func GetSupportedLocales() []string {
	entries, err := fs.ReadDir(embeddedLocales, "locales")
	if err != nil {
		// Fallback to English if embedded FS cannot be read
		return []string{"en-US"}
	}

	locales := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !strings.HasSuffix(name, ".json") {
			continue
		}

		// Extract locale code by removing .json extension
		locale := strings.TrimSuffix(name, ".json")
		locales = append(locales, locale)
	}

	// Sort for consistent ordering
	sort.Strings(locales)

	return locales
}

// NewTranslator creates an i18n translator with embedded locale translations.
//
// It loads translation files that are embedded in the package binary,
// providing a batteries-included translation experience.
//
// The created translator:
//   - Loads from embedded locale files (no external files needed)
//   - Uses "en-US" as the default/fallback locale
//   - Sets the requested locale as the current locale
//   - Supports all locales returned by GetSupportedLocales()
//
// After creating the translator, pass it to SetTranslator() to enable
// automatic translation of all error messages in this package.
//
// If the requested locale is not supported, an error is returned. Use
// GetSupportedLocales() to see the list of available locales.
//
// Auto-Detection:
//
// Call without arguments or with an empty string to auto-detect the locale
// from system environment variables (LC_ALL, LC_MESSAGES, LANG). If detection
// fails or the detected locale is not supported, it falls back to "en-US".
//
// Example - Auto-Detect Locale (Recommended):
//
//	// Auto-detect locale from system environment
//	translator, err := f5matrix.NewTranslator()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	f5matrix.SetTranslator(translator)
//
// Example - Specific Language:
//
//	// Enable English translations
//	translator, err := f5matrix.NewTranslator("en-US")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	f5matrix.SetTranslator(translator)
//
// Parameters:
//   - locale: Optional locale code (e.g., "en-US"). Omit or pass empty string for auto-detect
//
// Returns:
//   - *i18n.Translator: Configured translator instance
//   - error: Error if locale is not supported or initialization fails
func NewTranslator(locale ...string) (*i18n.Translator, error) {
	// Determine locale: use provided locale or auto-detect
	selectedLocale := ""
	if len(locale) > 0 && locale[0] != "" {
		selectedLocale = locale[0]
	} else {
		selectedLocale = DetectLocale()
	}

	loader := &embedFSLoader{
		fs:      embeddedLocales,
		baseDir: "locales",
	}

	// Verify the locale file exists before creating translator
	_, err := loader.Load(selectedLocale)
	if err != nil {
		return nil, fmt.Errorf("locale %s is not supported: %w", selectedLocale, err)
	}

	translator, err := i18n.New(
		i18n.WithLoader(loader),
		i18n.WithDefaultLocale("en-US"),
	)
	if err != nil {
		return nil, err
	}

	// Set the requested locale
	translator.SetLocale(selectedLocale)

	return translator, nil
}
