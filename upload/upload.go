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

import (
	"io"

	"github.com/Nehonix-Team/VexUI/theme"
)

// DefaultMaxBytes is the default per-file size limit (10 MiB).
const DefaultMaxBytes = theme.DefaultMaxUploadBytes

// DefaultMaxFiles is the default maximum number of queued files.
const DefaultMaxFiles = theme.DefaultMaxUploadFiles

// DefaultChunkSize is the default streaming chunk size (256 KiB).
const DefaultChunkSize = theme.DefaultUploadChunkSize

// Config defines typed configuration options for <FileUpload />.
type Config = theme.UploadConfig

// Item represents one file staged in the upload preview queue.
type Item = theme.UploadItem

// Chunk represents one streamed slice of an uploaded file.
type Chunk = theme.UploadChunk

// StreamChunks reads r in fixed-size slices and calls onChunk with progress (0..100).
func StreamChunks(r io.Reader, totalSize int64, chunkSize int, onChunk func(chunk Chunk) error) error {
	return theme.StreamUploadChunks(r, totalSize, chunkSize, onChunk)
}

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

// PickerOptions configures a programmatic file picker triggered from Go code.
type PickerOptions = theme.UploadPickerConfig

// DefaultPickerOptions returns sensible defaults for <FilePicker />.
func DefaultPickerOptions() PickerOptions {
	return theme.DefaultUploadPickerConfig()
}

// Open triggers the OS file picker for a mounted <FilePicker id="..."> (or any
// hidden file input with data-vx-picker="<id>") without needing a dropzone or
// inline HTML wrapper inside every menu item.
//
// Example inside an onClick handler:
//
//	onClick={() => upload.Open(ctx, "chat-media")}
func Open(ctx interface{ ExecJS(string, any) }, pickerID string) {
	if ctx == nil || pickerID == "" {
		return
	}
	ctx.ExecJS(`(function(){var el=document.querySelector('[data-vx-picker="`+pickerID+`"]');if(el){el.click();}})();`, nil)
}
