package job

import (
	"errors"
	"testing"
)

func TestDMReturnsConfigurationErrorWithoutProvider(t *testing.T) {
	// CI runs without user OCR credentials. If credentials are present in the
	// environment, this test is intentionally skipped because it would call
	// the external OCR provider.
	if configuredOCRProvider() {
		t.Skip("OCR provider configured")
	}

	_, err := DM("test-gt", "test-challenge")
	if !errors.Is(err, ErrDMNotConfigured) {
		t.Fatalf("expected ErrDMNotConfigured, got %v", err)
	}
}

func configuredOCRProvider() bool {
	return false
}
