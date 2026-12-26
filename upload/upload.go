// Package upload exposes the public Go configuration helpers, validation
// functions, and types for VexUI's <FileUpload /> component.
//
// Usage inside any .gox component or Go flow:
//
//	from "vexui" use { FileUpload }
//	import "vexui/upload"
//
//	cfg := upload.ImageConfig(5 << 20)
//	<FileUpload config={cfg} onConfirm={handleConfirm} />
package upload

import "github.com/Nehonix-Team/VexUI/theme"

// DefaultMaxBytes is the default per-file size limit (10 MiB).
const DefaultMaxBytes = theme.DefaultMaxUploadBytes

// DefaultMaxFiles is the default maximum number of queued files.
const DefaultMaxFiles = theme.DefaultMaxUploadFiles

// Config defines typed configuration options for <FileUpload />.
type Config = theme.UploadConfig

// Item represents one file staged in the upload preview queue.
type Item = theme.UploadItem

// DefaultConfig returns sensible defaults for general file uploads with preview.
func DefaultConfig() Config {
	return theme.DefaultUploadConfig()
}

// ImageConfig returns a preset tuned for image uploads with preview and crop enabled.
func ImageConfig(maxBytes int64) Config {
	return theme.ImageUploadConfig(maxBytes)
}

// FormatBytes formats a byte size into a human-readable string (B, KB, MB, GB).
func FormatBytes(n int64) string {
	return theme.FormatUploadBytes(n)
}

// IsImageMIME reports whether mime represents a browser-renderable image type.
func IsImageMIME(mime string) bool {
	return theme.IsImageMIME(mime)
}

// MatchesAccept checks whether a file's MIME type or name matches an HTML accept filter.
func MatchesAccept(mime, name, accept string) bool {
	return theme.MatchesUploadAccept(mime, name, accept)
}

// ValidateFile validates a single file against cfg.
func ValidateFile(name, mime string, size int64, cfg Config) error {
	return theme.ValidateUploadFile(name, mime, size, cfg)
}

// DataURL encodes raw bytes into a data URI suitable for <img> previews.
func DataURL(mime string, data []byte) string {
	return theme.UploadDataURL(mime, data)
}
