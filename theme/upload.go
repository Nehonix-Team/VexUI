package theme

import (
	"encoding/base64"
	"fmt"
	"strings"
)

// DefaultMaxUploadBytes is the default per-file upload limit (10 MiB).
const DefaultMaxUploadBytes int64 = 10 << 20

// DefaultMaxUploadFiles is the default maximum number of queued files.
const DefaultMaxUploadFiles = 8

// UploadConfig defines typed configuration options for <FileUpload />.
// It can be constructed from any Go package or flow via `import "vexui/upload"`.
type UploadConfig struct {
	Accept        string // MIME / extension filter, e.g. "image/*" or ".png,.jpg,.pdf"
	Multiple      bool   // Allow selecting multiple files
	MaxSizeBytes  int64  // Maximum size per file in bytes (0 = no extra limit)
	MaxFiles      int    // Maximum number of files queued before confirmation
	EnablePreview bool   // Render preview cards before confirmation
	PreviewMode   string // "inline" (default) or "overlay" (rounded modal preview)
	EnableCrop    bool   // Enable image crop UI for image files
	TargetURL     string // Optional custom HTTP upload route (upload:to)
	Label         string // Heading shown inside the dropzone
	Hint          string // Secondary hint line shown inside the dropzone
	ConfirmLabel  string // Label for the confirm action button
	ClearLabel    string // Label for the clear action button
}

// DefaultUploadConfig returns sensible defaults for general file uploads with preview.
func DefaultUploadConfig() UploadConfig {
	return UploadConfig{
		Accept:        "",
		Multiple:      true,
		MaxSizeBytes:  DefaultMaxUploadBytes,
		MaxFiles:      DefaultMaxUploadFiles,
		EnablePreview: true,
		PreviewMode:   "inline",
		EnableCrop:    true,
		Label:         "Drop files here or click to browse",
		Hint:          "Images are previewed and can be cropped before confirmation",
		ConfirmLabel:  "Confirm Upload",
		ClearLabel:    "Clear all",
	}
}

// ImageUploadConfig returns a preset tuned for image uploads with cropping enabled.
func ImageUploadConfig(maxBytes int64) UploadConfig {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxUploadBytes
	}
	cfg := DefaultUploadConfig()
	cfg.Accept = "image/*"
	cfg.MaxSizeBytes = maxBytes
	cfg.EnablePreview = true
	cfg.EnableCrop = true
	cfg.Label = "Drop images here or click to browse"
	cfg.Hint = fmt.Sprintf("PNG, JPG, WebP up to %s — crop before confirming", FormatUploadBytes(maxBytes))
	return cfg
}

// UploadItem represents one file staged in the upload preview queue.
type UploadItem struct {
	ID      string
	Name    string
	Size    int64
	MIME    string
	DataURL string
	IsImage bool
	Cropped bool
}

// FormatUploadBytes formats a byte size into a human-readable string (B, KB, MB, GB).
func FormatUploadBytes(n int64) string {
	if n < 0 {
		n = 0
	}
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024.0)
	case n < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024.0*1024.0))
	default:
		return fmt.Sprintf("%.2f GB", float64(n)/(1024.0*1024.0*1024.0))
	}
}

// IsImageMIME reports whether mime represents a browser-renderable image type.
func IsImageMIME(mime string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(mime)), "image/")
}

// MatchesUploadAccept checks whether a file's MIME type or extension matches cfg.Accept.
func MatchesUploadAccept(mime, name, accept string) bool {
	accept = strings.TrimSpace(accept)
	if accept == "" {
		return true
	}
	mime = strings.ToLower(strings.TrimSpace(mime))
	lowerName := strings.ToLower(strings.TrimSpace(name))
	for _, raw := range strings.Split(accept, ",") {
		tok := strings.ToLower(strings.TrimSpace(raw))
		if tok == "" || tok == "*/*" {
			return true
		}
		if strings.HasPrefix(tok, ".") {
			if strings.HasSuffix(lowerName, tok) {
				return true
			}
			continue
		}
		if strings.HasSuffix(tok, "/*") {
			prefix := strings.TrimSuffix(tok, "*")
			if strings.HasPrefix(mime, prefix) {
				return true
			}
			continue
		}
		if mime == tok {
			return true
		}
	}
	return false
}

// ValidateUploadFile validates a single file against cfg.
func ValidateUploadFile(name, mime string, size int64, cfg UploadConfig) error {
	if cfg.MaxSizeBytes > 0 && size > cfg.MaxSizeBytes {
		return fmt.Errorf("%s exceeds the %s limit", name, FormatUploadBytes(cfg.MaxSizeBytes))
	}
	if !MatchesUploadAccept(mime, name, cfg.Accept) {
		return fmt.Errorf("%s is not an accepted file type (%s)", name, cfg.Accept)
	}
	return nil
}

// UploadDataURL encodes raw bytes into a data URI suitable for <img> previews.
func UploadDataURL(mime string, data []byte) string {
	if mime == "" {
		mime = "application/octet-stream"
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
}
