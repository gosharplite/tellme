package tools

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// Round 099 (ADR 0069 D5/D6; research Decisions 4–6): read_video's content sniff.
// Both walkers parse untrusted bytes, so every declared size is compared AS
// uint64 against the bytes remaining in its parent BEFORE any conversion to int,
// and the walk only SUB-SLICES the already-read file — it never allocates from a
// declared size. A structural error anywhere yields `unknown content`.

// The closed set of kinds a refusal can name (ADR 0069 D6).
const (
	foundMatroska     = "a Matroska video"
	foundAVI          = "an AVI video"
	foundPicture      = "a picture"
	foundMP4NoVideo   = "an MP4-family file with no video track"
	foundWebMNoVideo  = "a WebM file with no video track"
	foundUnknown      = "unknown content"
	videoMIMEMP4      = "video/mp4"
	videoMIMEWebM     = "video/webm"
	maxEBMLHeaderSize = 4 << 10
)

// errStructure marks a malformed box / element (a truncated header, a size
// smaller than its header or larger than its parent, a 0x00 vint lead byte).
var errStructure = errors.New("malformed container structure")

// sniffVideo resolves a file's video MIME type from its CONTENT, or — when it is
// not a supported video — the closed-set kind it found. Exactly one of the two
// results is non-empty.
func sniffVideo(data []byte) (mime, found string) {
	switch {
	case len(data) >= 8 && string(data[4:8]) == "ftyp":
		return sniffMP4(data)
	case bytes.HasPrefix(data, []byte{0x1A, 0x45, 0xDF, 0xA3}):
		return sniffWebM(data)
	case len(data) >= 12 && bytes.HasPrefix(data, []byte("RIFF")) && string(data[8:12]) == "AVI ":
		return "", foundAVI
	}
	if _, ok := imageMIME(data); ok {
		return "", foundPicture
	}
	return "", foundUnknown
}

// ---- ISO-BMFF (MP4 / QuickTime) ----------------------------------------------

// span is the bounds-checked window both walkers share: the sibling items of one
// parent live in buf[off:end]. Every advance is checked against remaining().
type span struct {
	buf []byte
	off int
	end int
}

// remaining is the number of bytes left in the window.
func (s span) remaining() int { return s.end - s.off }

// boxCursor walks the sibling boxes in a span.
type boxCursor struct{ span }

// box is one ISO-BMFF box: its 4-byte type and a cursor over its body.
type box struct {
	kind string
	body boxCursor
}

// next returns the next sibling box; done is true at the end of the parent.
// Sizes: a uint32; 1 → a uint64 largesize follows; 0 → to the end of the parent.
func (c *boxCursor) next() (b box, done bool, err error) {
	remaining := uint64(c.remaining())
	if remaining == 0 {
		return box{}, true, nil
	}
	if remaining < 8 {
		return box{}, false, errStructure
	}
	size := uint64(binary.BigEndian.Uint32(c.buf[c.off:]))
	kind := string(c.buf[c.off+4 : c.off+8])
	header := uint64(8)
	switch size {
	case 1:
		if remaining < 16 {
			return box{}, false, errStructure
		}
		size = binary.BigEndian.Uint64(c.buf[c.off+8:])
		header = 16
	case 0:
		size = remaining
	}
	if size < header || size > remaining {
		return box{}, false, errStructure
	}
	start := c.off
	c.off += int(size)
	return box{kind: kind, body: boxCursor{span{buf: c.buf, off: start + int(header), end: c.off}}}, false, nil
}

// child returns the first direct child of kind in c, or ok=false.
func (c boxCursor) child(kind string) (b box, ok bool, err error) {
	for {
		b, done, err := c.next()
		if err != nil || done {
			return box{}, false, err
		}
		if b.kind == kind {
			return b, true, nil
		}
	}
}

// sniffMP4 requires a leading `ftyp` box AND a `moov → trak → mdia → hdlr`
// whose handler_type is `vide` (the brand never decides). `moov` may sit anywhere
// at top level; the walk returns at the first video track.
func sniffMP4(data []byte) (mime, found string) {
	top := boxCursor{span{buf: data, end: len(data)}}
	if first, _, err := top.next(); err != nil || first.kind != "ftyp" {
		return "", foundUnknown
	}
	for {
		b, done, err := top.next()
		if err != nil {
			return "", foundUnknown
		}
		if done {
			return "", foundMP4NoVideo
		}
		if b.kind != "moov" {
			continue
		}
		video, err := moovHasVideoTrack(b.body)
		if err != nil {
			return "", foundUnknown
		}
		if video {
			return videoMIMEMP4, ""
		}
	}
}

// moovHasVideoTrack reports whether any `trak` in moov has a `mdia` whose DIRECT
// `hdlr` child names `vide`. (QuickTime's `minf` holds a second, data-reference
// `hdlr`; it is never read.)
func moovHasVideoTrack(moov boxCursor) (bool, error) {
	for {
		trak, done, err := moov.next()
		if err != nil || done {
			return false, err
		}
		if trak.kind != "trak" {
			continue
		}
		mdia, ok, err := trak.body.child("mdia")
		if err != nil {
			return false, err
		}
		if !ok {
			continue
		}
		handler, err := hdlrHandler(mdia.body)
		if err != nil {
			return false, err
		}
		if handler == "vide" {
			return true, nil
		}
	}
}

// hdlrHandler returns the handler_type of mdia's direct `hdlr` FullBox: body =
// version/flags (4) + pre_defined / component type (4) + handler_type (4) — i.e.
// box offset 16 for an 8-byte header. "" when mdia has no hdlr.
func hdlrHandler(mdia boxCursor) (string, error) {
	hdlr, ok, err := mdia.child("hdlr")
	if err != nil || !ok {
		return "", err
	}
	if hdlr.body.remaining() < 12 {
		return "", errStructure
	}
	return string(hdlr.body.buf[hdlr.body.off+8 : hdlr.body.off+12]), nil
}

// ---- EBML (WebM / Matroska) --------------------------------------------------

// EBML element IDs the sniff reads.
var (
	ebmlHeaderID    = []byte{0x1A, 0x45, 0xDF, 0xA3}
	ebmlDocTypeID   = []byte{0x42, 0x82}
	ebmlSegmentID   = []byte{0x18, 0x53, 0x80, 0x67}
	ebmlTracksID    = []byte{0x16, 0x54, 0xAE, 0x6B}
	ebmlEntryID     = []byte{0xAE}
	ebmlTrackTypeID = []byte{0x83}
	ebmlClusterID   = []byte{0x1F, 0x43, 0xB6, 0x75}
)

// ebmlCursor walks the sibling elements in a span.
type ebmlCursor struct{ span }

// element is one EBML element: its raw ID bytes and a cursor over its data.
type element struct {
	id      []byte
	body    ebmlCursor
	unknown bool // the data size had every value bit set ("unknown size")
}

// vintLength is the byte length of the vint whose first byte is b (1–8), or 0
// for the invalid lead byte 0x00.
func vintLength(b byte) int {
	for n := 1; n <= 8; n++ {
		if b&(0x80>>(n-1)) != 0 {
			return n
		}
	}
	return 0
}

// next returns the next sibling element. An unknown-size element extends to the
// end of its parent; the caller decides whether that is legal.
func (c *ebmlCursor) next() (e element, done bool, err error) {
	if c.remaining() == 0 {
		return element{}, true, nil
	}
	idLen := vintLength(c.buf[c.off])
	if idLen == 0 || idLen > 4 || c.end-c.off < idLen+1 {
		return element{}, false, errStructure
	}
	id := c.buf[c.off : c.off+idLen]
	szOff := c.off + idLen
	szLen := vintLength(c.buf[szOff])
	if szLen == 0 || c.end-szOff < szLen {
		return element{}, false, errStructure
	}
	value := uint64(c.buf[szOff] & (0xFF >> szLen))
	allOnes := value == uint64(0xFF>>szLen)
	for _, b := range c.buf[szOff+1 : szOff+szLen] {
		value = value<<8 | uint64(b)
		allOnes = allOnes && b == 0xFF
	}
	start := szOff + szLen
	remaining := uint64(c.end - start)
	if allOnes {
		c.off = c.end
		return element{id: id, body: ebmlCursor{span{buf: c.buf, off: start, end: c.end}}, unknown: true}, false, nil
	}
	if value > remaining {
		return element{}, false, errStructure
	}
	c.off = start + int(value)
	return element{id: id, body: ebmlCursor{span{buf: c.buf, off: start, end: c.off}}}, false, nil
}

// sniffWebM requires the EBML header's DocType to be `webm` (NUL-trimmed) AND a
// `Tracks` element before the first `Cluster` with a TrackEntry whose TrackType
// is 1 (video). DocType `matroska` is refused as a Matroska video.
func sniffWebM(data []byte) (mime, found string) {
	top := ebmlCursor{span{buf: data, end: len(data)}}
	header, _, err := top.next()
	if err != nil || header.unknown || !bytes.Equal(header.id, ebmlHeaderID) ||
		header.body.remaining() > maxEBMLHeaderSize {
		return "", foundUnknown
	}
	docType, err := ebmlDocType(header.body)
	switch {
	case err != nil || docType == "":
		return "", foundUnknown
	case docType == "matroska":
		return "", foundMatroska
	case docType != "webm":
		return "", foundUnknown
	}
	segment, ok, err := ebmlFind(top, ebmlSegmentID)
	if err != nil || !ok {
		return "", foundUnknown
	}
	video, err := segmentHasVideoTrack(segment.body)
	switch {
	case err != nil:
		return "", foundUnknown
	case video:
		return videoMIMEWebM, ""
	}
	return "", foundWebMNoVideo
}

// ebmlDocType returns the header's DocType string with trailing NULs trimmed;
// unknown header children (incl. Void / CRC-32) are skipped by size.
func ebmlDocType(header ebmlCursor) (string, error) {
	el, ok, err := ebmlFind(header, ebmlDocTypeID)
	if err != nil || !ok {
		return "", err
	}
	return string(bytes.TrimRight(el.body.buf[el.body.off:el.body.end], "\x00")), nil
}

// ebmlFind returns the first sibling element with id in c. A known-size element
// is skipped by its size; an unknown-size element other than the one sought is a
// structural error (its extent cannot be skipped).
func ebmlFind(c ebmlCursor, id []byte) (element, bool, error) {
	for {
		el, done, err := c.next()
		if err != nil || done {
			return element{}, false, err
		}
		if bytes.Equal(el.id, id) {
			return el, true, nil
		}
		if el.unknown {
			return element{}, false, errStructure
		}
	}
}

// segmentHasVideoTrack walks the Segment's children until `Tracks` (stopping at
// the first `Cluster` — Tracks must precede the media) and reports whether any
// TrackEntry has TrackType 1.
func segmentHasVideoTrack(segment ebmlCursor) (bool, error) {
	for {
		el, done, err := segment.next()
		if err != nil || done {
			return false, err
		}
		switch {
		case bytes.Equal(el.id, ebmlClusterID):
			return false, nil
		case bytes.Equal(el.id, ebmlTracksID):
			return tracksHaveVideo(el.body)
		case el.unknown:
			return false, errStructure
		}
	}
}

// tracksHaveVideo reports whether any TrackEntry in tracks has TrackType 1.
func tracksHaveVideo(tracks ebmlCursor) (bool, error) {
	for {
		entry, done, err := tracks.next()
		if err != nil || done {
			return false, err
		}
		if !bytes.Equal(entry.id, ebmlEntryID) {
			continue
		}
		tt, ok, err := ebmlFind(entry.body, ebmlTrackTypeID)
		if err != nil {
			return false, err
		}
		if ok && ebmlUint(tt.body) == 1 {
			return true, nil
		}
	}
}

// ebmlUint decodes an EBML unsigned integer (big-endian, at most 8 bytes; a
// longer payload is not a valid uint and decodes as 0).
func ebmlUint(c ebmlCursor) uint64 {
	raw := c.buf[c.off:c.end]
	if len(raw) > 8 {
		return 0
	}
	var v uint64
	for _, b := range raw {
		v = v<<8 | uint64(b)
	}
	return v
}
