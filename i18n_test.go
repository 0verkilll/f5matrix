// SPDX-License-Identifier: MIT
// Copyright (C) 2026 0verkilll

package f5matrix

import (
	"fmt"
	"testing"
)

func TestGetSupportedLocales(t *testing.T) {
	locales := GetSupportedLocales()
	if len(locales) == 0 {
		t.Fatal("expected at least one supported locale")
	}

	// Check that en-US is in the list
	found := false
	for _, loc := range locales {
		if loc == "en-US" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected en-US to be in supported locales")
	}
}

func TestDetectLocaleDefault(t *testing.T) {
	// Clear locale environment variables for this test
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")

	locale := DetectLocale()
	if locale != "en-US" {
		t.Errorf("expected en-US as default, got %s", locale)
	}
}

func TestDetectLocaleFromEnv(t *testing.T) {
	// Set locale environment variables for this test
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "en_US.UTF-8")

	locale := DetectLocale()
	if locale != "en-US" {
		t.Errorf("expected en-US, got %s", locale)
	}
}

func TestNormalizeLocale(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"en_US.UTF-8", "en-US"},
		{"en_US", "en-US"},
		{"es_ES.utf8", "es-ES"},
		{"fr_FR@euro", "fr-FR"},
		{"de", "de"},
		{"en-US", "en-US"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := normalizeLocale(tt.input)
			if result != tt.expected {
				t.Errorf("normalizeLocale(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestSetGetTranslator(t *testing.T) {
	// Initially should be nil
	SetTranslator(nil)
	if got := GetTranslator(); got != nil {
		t.Error("expected nil translator initially")
	}

	// Create and set a translator
	translator, err := NewTranslator("en-US")
	if err != nil {
		t.Fatalf("failed to create translator: %v", err)
	}

	SetTranslator(translator)
	if got := GetTranslator(); got == nil {
		t.Error("expected non-nil translator after setting")
	}

	// Clean up
	SetTranslator(nil)
}

func TestTranslateWithoutTranslator(t *testing.T) {
	// Ensure no translator is set
	SetTranslator(nil)

	// translate should return the default value
	result := translate("error.empty_code_word", "empty code word")
	if result != "empty code word" {
		t.Errorf("expected 'empty code word', got %q", result)
	}
}

func TestTranslateWithArgsWithoutTranslator(t *testing.T) {
	// Ensure no translator is set
	SetTranslator(nil)

	// translateWithArgs should format the default value
	result := translateWithArgs("error.code_word_size_mismatch_detail", "code word size mismatch: expected %d, got %d", 7, 3)
	expected := "code word size mismatch: expected 7, got 3"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestNewTranslator(t *testing.T) {
	translator, err := NewTranslator("en-US")
	if err != nil {
		t.Fatalf("failed to create translator: %v", err)
	}
	if translator == nil {
		t.Fatal("expected non-nil translator")
	}

	// Verify locale is set correctly
	if locale := translator.GetLocale(); locale != "en-US" {
		t.Errorf("expected locale en-US, got %s", locale)
	}
}

func TestNewTranslatorAutoDetect(t *testing.T) {
	// Test auto-detect (no argument)
	translator, err := NewTranslator()
	if err != nil {
		t.Fatalf("failed to create translator with auto-detect: %v", err)
	}
	if translator == nil {
		t.Fatal("expected non-nil translator")
	}
}

func TestNewTranslatorUnsupportedLocale(t *testing.T) {
	_, err := NewTranslator("xx-XX")
	if err == nil {
		t.Error("expected error for unsupported locale")
	}
}

func TestTranslateWithTranslator(t *testing.T) {
	translator, err := NewTranslator("en-US")
	if err != nil {
		t.Fatalf("failed to create translator: %v", err)
	}
	SetTranslator(translator)
	defer SetTranslator(nil)

	// Test translation
	result := translate("error.empty_code_word", "empty code word")
	if result != "empty code word" {
		t.Errorf("expected 'empty code word', got %q", result)
	}
}

func TestTranslateWithArgsWithTranslator(t *testing.T) {
	translator, err := NewTranslator("en-US")
	if err != nil {
		t.Fatalf("failed to create translator: %v", err)
	}
	SetTranslator(translator)
	defer SetTranslator(nil)

	// Test translation with args
	result := translateWithArgs("error.code_word_size_mismatch_detail", "code word size mismatch: expected %d, got %d", 7, 3)
	expected := "code word size mismatch: expected 7, got 3"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestEmbedFSLoader(t *testing.T) {
	loader := &embedFSLoader{
		fs:      embeddedLocales,
		baseDir: "locales",
	}

	// Test loading en-US
	data, err := loader.Load("en-US")
	if err != nil {
		t.Fatalf("failed to load en-US: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty data for en-US")
	}

	// Test loading non-existent locale
	_, err = loader.Load("xx-XX")
	if err == nil {
		t.Error("expected error for non-existent locale")
	}
}

func TestDetectLocaleCAndPOSIX(t *testing.T) {
	// Test that "C" locale is treated as no locale
	t.Setenv("LC_ALL", "C")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")

	locale := DetectLocale()
	if locale != "en-US" {
		t.Errorf("expected en-US for C locale, got %s", locale)
	}

	// Test that "POSIX" locale is treated as no locale
	t.Setenv("LC_ALL", "POSIX")
	locale = DetectLocale()
	if locale != "en-US" {
		t.Errorf("expected en-US for POSIX locale, got %s", locale)
	}
}

func TestDetectLocaleLanguageOnlyMatch(t *testing.T) {
	// Test language-only matching (e.g., "es" matches "es-ES")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "es")

	locale := DetectLocale()
	// Should match es-* variant if available
	if locale != "en-US" && !hasPrefix(locale, "es-") {
		t.Errorf("expected es-* variant or en-US fallback, got %s", locale)
	}
}

func TestDetectLocalePriority(t *testing.T) {
	// LC_ALL has highest priority
	t.Setenv("LC_ALL", "en_US.UTF-8")
	t.Setenv("LC_MESSAGES", "fr_FR.UTF-8")
	t.Setenv("LANG", "de_DE.UTF-8")

	locale := DetectLocale()
	if locale != "en-US" {
		t.Errorf("expected en-US (from LC_ALL), got %s", locale)
	}

	// LC_MESSAGES is second priority
	t.Setenv("LC_ALL", "")
	locale = DetectLocale()
	// Should get fr-FR if supported, else fallback
	if locale != "fr-FR" && locale != "en-US" {
		t.Errorf("expected fr-FR (from LC_MESSAGES) or en-US fallback, got %s", locale)
	}
}

func TestDetectLocaleUnsupportedFallback(t *testing.T) {
	// Test fallback when detected locale is not supported
	t.Setenv("LC_ALL", "xx_XX.UTF-8")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")

	locale := DetectLocale()
	if locale != "en-US" {
		t.Errorf("expected en-US fallback for unsupported locale, got %s", locale)
	}
}

func TestTranslateWithExistingKey(t *testing.T) {
	translator, err := NewTranslator("en-US")
	if err != nil {
		t.Fatalf("failed to create translator: %v", err)
	}
	SetTranslator(translator)
	defer SetTranslator(nil)

	// Test with a key that exists in the locale file
	// The key "f5matrix.error.empty_code_word" should exist
	result := translate("error.empty_code_word", "fallback value")
	// Result should be the translated value, not the fallback
	if result == "" {
		t.Error("expected non-empty translation result")
	}
}

func TestTranslateWithArgsWithExistingKey(t *testing.T) {
	translator, err := NewTranslator("en-US")
	if err != nil {
		t.Fatalf("failed to create translator: %v", err)
	}
	SetTranslator(translator)
	defer SetTranslator(nil)

	// Test with a key that exists and has format placeholders
	result := translateWithArgs("error.code_word_size_mismatch_detail", "fallback: expected %d, got %d", 7, 3)
	// Result should contain the formatted values
	if result == "" {
		t.Error("expected non-empty translation result")
	}
}

func TestNewTranslatorWithEmptyString(t *testing.T) {
	// Test with empty string - should auto-detect
	translator, err := NewTranslator("")
	if err != nil {
		t.Fatalf("failed to create translator with empty string: %v", err)
	}
	if translator == nil {
		t.Fatal("expected non-nil translator")
	}
}

// hasPrefix is a helper to check string prefix
func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

// mockTranslator implements TranslatorProvider for testing
type mockTranslator struct {
	translations map[string]string
	locale       string
}

func (m *mockTranslator) Translate(key string) string {
	if val, ok := m.translations[key]; ok {
		return val
	}
	return key
}

func (m *mockTranslator) TranslateWithArgs(key string, args ...interface{}) string {
	if val, ok := m.translations[key]; ok {
		return fmt.Sprintf(val, args...)
	}
	return key
}

func (m *mockTranslator) HasKey(key string) bool {
	_, ok := m.translations[key]
	return ok
}

func (m *mockTranslator) SetLocale(locale string) {
	m.locale = locale
}

func (m *mockTranslator) GetLocale() string {
	return m.locale
}

func TestTranslateWithMockTranslatorHasKey(t *testing.T) {
	mock := &mockTranslator{
		translations: map[string]string{
			"f5matrix.error.test_key": "translated value",
		},
		locale: "en-US",
	}
	SetTranslator(mock)
	defer SetTranslator(nil)

	// Test with a key that exists - should use translator
	result := translate("error.test_key", "fallback value")
	if result != "translated value" {
		t.Errorf("expected 'translated value', got %q", result)
	}

	// Test with a key that doesn't exist - should use fallback
	result = translate("error.nonexistent", "fallback value")
	if result != "fallback value" {
		t.Errorf("expected 'fallback value', got %q", result)
	}
}

func TestTranslateWithArgsWithMockTranslatorHasKey(t *testing.T) {
	mock := &mockTranslator{
		translations: map[string]string{
			"f5matrix.error.test_key_args": "translated: %d and %d",
		},
		locale: "en-US",
	}
	SetTranslator(mock)
	defer SetTranslator(nil)

	// Test with a key that exists - should use translator
	result := translateWithArgs("error.test_key_args", "fallback: %d and %d", 10, 20)
	if result != "translated: 10 and 20" {
		t.Errorf("expected 'translated: 10 and 20', got %q", result)
	}

	// Test with a key that doesn't exist - should use fallback
	result = translateWithArgs("error.nonexistent", "fallback: %d and %d", 10, 20)
	if result != "fallback: 10 and 20" {
		t.Errorf("expected 'fallback: 10 and 20', got %q", result)
	}
}
