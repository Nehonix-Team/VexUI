package upload_test

import (
	"testing"

	"github.com/Nehonix-Team/VexUI/upload"
)

func TestFormatBytes(t *testing.T) {
	if got := upload.FormatBytes(512); got != "512 B" {
		t.Fatalf("expected 512 B, got %q", got)
	}
	if got := upload.FormatBytes(2048); got != "2.0 KB" {
		t.Fatalf("expected 2.0 KB, got %q", got)
	}
	if got := upload.FormatBytes(5 << 20); got != "5.0 MB" {
		t.Fatalf("expected 5.0 MB, got %q", got)
	}
}

func TestValidateFile(t *testing.T) {
	cfg := upload.ImageConfig(2 << 20)
	if err := upload.ValidateFile("avatar.png", "image/png", 1<<20, cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := upload.ValidateFile("huge.png", "image/png", 3<<20, cfg); err == nil {
		t.Fatalf("expected size error")
	}
	if err := upload.ValidateFile("doc.pdf", "application/pdf", 100, cfg); err == nil {
		t.Fatalf("expected type error")
	}
}
