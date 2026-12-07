package job

import (
	"errors"
	"testing"

	"github.com/starudream/miyoushe-task/config"
)

func TestDMReturnsConfigurationErrorWithoutProvider(t *testing.T) {
	if config.TT().Key != "" || config.C().RROCRKey != "" {
		t.Skip("OCR provider configured")
	}

	_, err := DM("test-gt", "test-challenge")
	if !errors.Is(err, ErrDMNotConfigured) {
		t.Fatalf("expected ErrDMNotConfigured, got %v", err)
	}
}
