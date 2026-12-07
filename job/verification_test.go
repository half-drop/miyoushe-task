package job

import (
	"errors"
	"testing"

	"github.com/starudream/miyoushe-task/config"
)

func TestDMConfiguration(t *testing.T) {
	if dmConfigured(config.Config{}) {
		t.Fatal("empty config must not enable automatic GeeTest solving")
	}
	if !dmConfigured(config.Config{TTOCR: config.TTOCR{Key: "test-key"}}) {
		t.Fatal("ttocr key should enable automatic GeeTest solving")
	}
	if !dmConfigured(config.Config{RROCRKey: "test-key"}) {
		t.Fatal("rrocr key should enable automatic GeeTest solving")
	}

	_, err := dm("gt", "challenge", config.Config{})
	if !errors.Is(err, ErrDMNotConfigured) {
		t.Fatalf("expected ErrDMNotConfigured, got %v", err)
	}
}
