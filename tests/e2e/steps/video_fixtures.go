package steps

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
)

// Round 099 (ADR 0069; tasks.md T007): minimal SYNTHETIC video fixtures for the
// E2E journey — the structures `read_video`'s content sniff reads, not decodable
// video. The real-encoder header slices live in
// internal/infrastructure/tools/testdata/video/ and are used by the unit pins.

// mp4Box frames one ISO-BMFF box: a big-endian 32-bit size (header included),
// the 4-byte type, then the payload.
func mp4Box(kind string, payload ...[]byte) []byte {
	body := bytes.Join(payload, nil)
	out := make([]byte, 8, 8+len(body))
	binary.BigEndian.PutUint32(out, uint32(8+len(body)))
	copy(out[4:], kind)
	return append(out, body...)
}

// mp4Hdlr builds an `hdlr` FullBox: version/flags (4) + pre_defined (4) +
// handler_type (4, at box offset 16) + reserved (12) + an empty name.
func mp4Hdlr(handler string) []byte {
	payload := make([]byte, 4+4, 4+4+4+12+1)
	payload = append(payload, handler...)
	payload = append(payload, make([]byte, 12+1)...)
	return mp4Box("hdlr", payload)
}

// mp4Ftyp builds an `ftyp` box with the given major brand and compatible brands.
func mp4Ftyp(major string, compatible ...string) []byte {
	payload := append([]byte(major), 0, 0, 2, 0) // minor version 0x200
	for _, c := range compatible {
		payload = append(payload, c...)
	}
	return mp4Box("ftyp", payload)
}

// mp4WithHandler is an `ftyp` + `moov → trak → mdia → hdlr(handler)` file.
func mp4WithHandler(handler string) []byte {
	return append(mp4Ftyp("isom", "isom", "iso2", "mp41"),
		mp4Box("moov", mp4Box("trak", mp4Box("mdia", mp4Hdlr(handler))))...)
}

// ebmlSize encodes an EBML element data size: one byte below 127, else the
// 8-byte form (marker 0x01 + 7 value bytes).
func ebmlSize(n int) []byte {
	if n < 127 {
		return []byte{0x80 | byte(n)}
	}
	out := make([]byte, 8)
	binary.BigEndian.PutUint64(out, uint64(n))
	out[0] = 0x01
	return out
}

// ebmlElem frames one EBML element: its ID bytes, its size vint, its payload.
func ebmlElem(id []byte, payload ...[]byte) []byte {
	body := bytes.Join(payload, nil)
	out := append(append([]byte{}, id...), ebmlSize(len(body))...)
	return append(out, body...)
}

// EBML element IDs the fixtures use.
var (
	ebmlHeaderID   = []byte{0x1A, 0x45, 0xDF, 0xA3}
	ebmlVersionID  = []byte{0x42, 0x86}
	ebmlDocTypeID  = []byte{0x42, 0x82}
	ebmlSegmentID  = []byte{0x18, 0x53, 0x80, 0x67}
	ebmlInfoID     = []byte{0x15, 0x49, 0xA9, 0x66}
	ebmlTracksID   = []byte{0x16, 0x54, 0xAE, 0x6B}
	ebmlEntryID    = []byte{0xAE}
	ebmlNumberID   = []byte{0xD7}
	ebmlTypeID     = []byte{0x83}
	ebmlCodecID    = []byte{0x86}
	ebmlClusterID  = []byte{0x1F, 0x43, 0xB6, 0x75}
	ebmlTimecodeID = []byte{0xE7}
)

// ebmlFile is an EBML header with docType, then a Segment holding Info, a Tracks
// element with one TrackEntry per trackType (1 video, 2 audio), and one Cluster.
func ebmlFile(docType string, trackTypes ...byte) []byte {
	header := ebmlElem(ebmlHeaderID,
		ebmlElem(ebmlVersionID, []byte{1}),
		ebmlElem(ebmlDocTypeID, []byte(docType)))
	var entries [][]byte
	for i, tt := range trackTypes {
		codec := "V_VP9"
		if tt != 1 {
			codec = "A_OPUS"
		}
		entries = append(entries, ebmlElem(ebmlEntryID,
			ebmlElem(ebmlNumberID, []byte{byte(i + 1)}),
			ebmlElem(ebmlTypeID, []byte{tt}),
			ebmlElem(ebmlCodecID, []byte(codec))))
	}
	segment := ebmlElem(ebmlSegmentID,
		ebmlElem(ebmlInfoID),
		ebmlElem(ebmlTracksID, entries...),
		ebmlElem(ebmlClusterID, ebmlElem(ebmlTimecodeID, []byte{0})))
	return append(header, segment...)
}

// videoBytes returns a minimal synthetic video of the named format (`MP4` or
// `WebM`) — the `in the {format} format` Given row.
func videoBytes(format string) ([]byte, error) {
	switch format {
	case "MP4":
		return mp4WithHandler("vide"), nil
	case "WebM":
		return ebmlFile("webm", 1), nil
	}
	return nil, fmt.Errorf("unsupported video format %q (want MP4 or WebM)", format)
}

// unsupportedVideoBytes returns the synthetic structure for one `{content}` value
// of the `whose content is "{content}"` Given row — none of them a supported video.
func unsupportedVideoBytes(content string) ([]byte, error) {
	switch content {
	case "a PNG picture":
		data, _ := imageBytes("PNG")
		return data, nil
	case "plain text":
		return []byte("this is plainly not a video"), nil
	case "a Matroska video":
		return ebmlFile("matroska", 1), nil
	case "an AVI video":
		riff := []byte("RIFF\x00\x00\x00\x00AVI LIST\x04\x00\x00\x00hdrl")
		binary.LittleEndian.PutUint32(riff[4:], uint32(len(riff)-8))
		return riff, nil
	case "a HEIC picture":
		return append(mp4Ftyp("heic", "mif1", "heic"), mp4Box("meta", make([]byte, 4))...), nil
	case "sound only, in the MP4 family":
		return mp4WithHandler("soun"), nil
	case "sound only, in the WebM format":
		return ebmlFile("webm", 2), nil
	}
	return nil, fmt.Errorf("unknown unsupported-video content %q", content)
}

// writeSparseVideo writes a valid synthetic MP4 at the start of the named work
// file and extends the file (sparsely) to exactly size bytes — the oversize Given
// rows. The size refusal is checked before the content is read (ADR 0069 D6).
func (sc *scenarioContext) writeSparseVideo(name string, size int64) error {
	p := filepath.Join(sc.workDir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.Create(p)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if _, err := f.Write(mp4WithHandler("vide")); err != nil {
		return err
	}
	return f.Truncate(size)
}
