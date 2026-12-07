package tools

import (
	"fmt"
	"io"
	"os"
)

// mediaRead is the outcome of readMediaFile: the bytes, or why there are none.
type mediaRead int

const (
	mediaReadOK       mediaRead = iota // data holds the whole file
	mediaReadIsDir                     // the path is a directory
	mediaReadTooLarge                  // the file exceeds the ceiling
)

// readMediaFile is the shared prelude of the media tools (`read_image`,
// `read_video`; round 099 refactor): open path, refuse a directory, refuse a file
// past maxBytes BY ITS SIZE (before reading — so a too-large file is never
// read), then read it whole, bounded one byte past the ceiling so a racing growth
// cannot exceed it silently. Each tool keeps its own refusal texts and sniff; an
// error is returned unwrapped for the caller to prefix with its tool name.
func readMediaFile(path string, maxBytes int) ([]byte, mediaRead, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, mediaReadOK, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, mediaReadOK, err
	}
	if info.IsDir() {
		return nil, mediaReadIsDir, nil
	}
	if info.Size() > int64(maxBytes) {
		return nil, mediaReadTooLarge, nil
	}
	data, err := io.ReadAll(io.LimitReader(f, int64(maxBytes)+1))
	if err != nil {
		return nil, mediaReadOK, err
	}
	if len(data) > maxBytes {
		return nil, mediaReadTooLarge, nil
	}
	return data, mediaReadOK, nil
}

// wrapReadErr prefixes a readMediaFile error with the tool's name.
func wrapReadErr(tool string, err error) error {
	return fmt.Errorf("%s: failed to read file: %w", tool, err)
}
