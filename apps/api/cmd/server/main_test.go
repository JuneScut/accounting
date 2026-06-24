package main

import (
	"testing"

	"accounting/apps/api/internal/config"
)

func TestNewImportClassifierReturnsNilWhenDeepSeekKeyMissing(t *testing.T) {
	classifier := newImportClassifier(config.Config{})
	if classifier != nil {
		t.Fatal("expected nil classifier without DeepSeek API key")
	}
}

func TestNewImportClassifierReturnsDeepSeekWhenKeyConfigured(t *testing.T) {
	classifier := newImportClassifier(config.Config{DeepSeekAPIKey: "test-key"})
	if classifier == nil {
		t.Fatal("expected classifier with DeepSeek API key")
	}
}
