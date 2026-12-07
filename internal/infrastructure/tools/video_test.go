package tools

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	domaintools "github.com/gosharplite/tellme/internal/domain/tools"
)

// Round 099 (ADR 0069) witness pins for read_video — tasks.md Phase 4W. The byte
// builders below are deliberately local (the E2E fixtures live in tests/e2e and
// are not importable here); the REAL encoder headers come from testdata/video.

// tBox frames one ISO-BMFF box (32-bit size).
func tBox(kind string, payload ...[]byte) []byte {
	body := bytes.Join(payload, nil)
	out := make([]byte, 8, 8+len(body))
	binary.BigEndian.PutUint32(out, uint32(8+len(body)))
	copy(out[4:], kind)
	return append(out, body...)
}

// tLargeBox frames a box with the 64-bit largesize form (size field == 1).
func tLargeBox(kind string, payload []byte) []byte {
	out := make([]byte, 16, 16+len(payload))
	binary.BigEndian.PutUint32(out, 1)
	copy(out[4:], kind)
	binary.BigEndian.PutUint64(out[8:], uint64(16+len(payload)))
	return append(out, payload...)
}

// tHdlr is an `hdlr` FullBox with handler_type at box offset 16.
func tHdlr(handler string) []byte {
	return tBox("hdlr", make([]byte, 8), []byte(handler), make([]byte, 13))
}

func tFtyp(brand string) []byte {
	return tBox("ftyp", []byte(brand), []byte{0, 0, 2, 0}, []byte(brand))
}

func tMoov(handler string) []byte {
	return tBox("moov", tBox("trak", tBox("mdia", tHdlr(handler))))
}

// tEl frames one EBML element with a 1-byte size.
func tEl(id []byte, payload ...[]byte) []byte {
	body := bytes.Join(payload, nil)
	return append(append(append([]byte{}, id...), 0x80|byte(len(body))), body...)
}

// tWebM builds an EBML header (with extra header children) + a Segment (known or
// unknown size) holding the given Segment children.
func tWebM(docType []byte, headerExtra []byte, unknownSegment bool, children ...[]byte) []byte {
	header := tEl(ebmlHeaderID, headerExtra, tEl(ebmlDocTypeID, docType))
	body := bytes.Join(children, nil)
	seg := append([]byte{}, ebmlSegmentID...)
	if unknownSegment {
		seg = append(seg, 0x01, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF)
	} else {
		seg = append(seg, 0x80|byte(len(body)))
	}
	return append(append(header, seg...), body...)
}

func tTracks(trackTypes ...byte) []byte {
	var entries [][]byte
	for _, tt := range trackTypes {
		entries = append(entries, tEl(ebmlEntryID, tEl(ebmlTrackTypeID, []byte{tt})))
	}
	return tEl(ebmlTracksID, entries...)
}

var tCluster = tEl(ebmlClusterID, []byte{0xE7, 0x81, 0x00})

// tElLong frames one EBML element with a 2-byte size (up to 16383 bytes).
func tElLong(id []byte, body []byte) []byte {
	size := []byte{0x40 | byte(len(body)>>8), byte(len(body))}
	return append(append(append([]byte{}, id...), size...), body...)
}

// sniffCase is one row of the sniff matrix: exactly one of mime / found is set.
type sniffCase struct {
	name  string
	data  []byte
	mime  string
	found string
}

func realHeader(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "video", name))
	if err != nil {
		t.Fatalf("real header %s: %v", name, err)
	}
	return data
}

func sniffMatrix(t testing.TB) []sniffCase {
	overrun := append(tFtyp("isom"), tMoov("vide")...)
	binary.BigEndian.PutUint32(overrun[len(tFtyp("isom")):], 1<<20) // moov claims more than the file
	sizeZeroMoov := append(tFtyp("isom"), tMoov("vide")...)
	binary.BigEndian.PutUint32(sizeZeroMoov[len(tFtyp("isom")):], 0) // "to end of file"
	return []sniffCase{
		// REAL encoder headers (testdata/video, ffmpeg 7.0.2 — see its README).
		{name: "real faststart mp4", data: realHeader(t, "mp4_faststart.mp4.header"), mime: videoMIMEMP4, found: ""},
		{name: "real moov-at-end mp4", data: realHeader(t, "mp4_moov_at_end.mp4.header"), mime: videoMIMEMP4, found: ""},
		{name: "real quicktime mov", data: realHeader(t, "quicktime.mov.header"), mime: videoMIMEMP4, found: ""},
		{name: "real fmp4 init", data: realHeader(t, "fmp4_init.mp4.header"), mime: videoMIMEMP4, found: ""},
		{name: "real audio-only isom mp4", data: realHeader(t, "audio_only.mp4.header"), mime: "", found: foundMP4NoVideo},
		{name: "real m4a", data: realHeader(t, "audio.m4a.header"), mime: "", found: foundMP4NoVideo},
		{name: "real vp9 webm", data: realHeader(t, "vp9.webm.header"), mime: videoMIMEWebM, found: ""},
		{name: "real opus-only webm", data: realHeader(t, "opus_only.webm.header"), mime: "", found: foundWebMNoVideo},
		{name: "real audio-first two-track mp4", data: realHeader(t, "audio_first.mp4.header"), mime: videoMIMEMP4, found: ""},
		// PR #213 review: rows that exercise a box BEFORE moov and a video track that is NOT the first trak.
		{name: "mdat before moov", data: append(append(tFtyp("isom"), tBox("mdat", []byte("payload"))...), tMoov("vide")...), mime: videoMIMEMP4, found: ""},
		{name: "sound trak before video trak", data: append(tFtyp("isom"), tBox("moov", tBox("trak", tBox("mdia", tHdlr("soun"))), tBox("trak", tBox("mdia", tHdlr("vide"))))...), mime: videoMIMEMP4, found: ""},
		{name: "ebml header past the 4 KiB cap", data: append(tElLong(ebmlHeaderID, append(tElLong([]byte{0xEC}, make([]byte, 4200)), tEl(ebmlDocTypeID, []byte("webm"))...)), tEl(ebmlSegmentID, tTracks(1))...), mime: "", found: foundUnknown}, // a valid video Segment follows, so only the cap refuses it
		{name: "subtitle-only webm", data: tWebM([]byte("webm"), nil, false, tTracks(17)), mime: "", found: foundWebMNoVideo},
		// Synthetic edge rows.
		{name: "largesize moov", data: append(tFtyp("isom"), tLargeBox("moov", tBox("trak", tBox("mdia", tHdlr("vide"))))...), mime: videoMIMEMP4, found: ""},
		{name: "size-0 last box", data: sizeZeroMoov, mime: videoMIMEMP4, found: ""},
		{name: "heic still", data: append(tFtyp("heic"), tBox("meta", make([]byte, 4))...), mime: "", found: foundMP4NoVideo},
		{name: "avif sequence", data: append(tFtyp("avis"), tMoov("pict")...), mime: "", found: foundMP4NoVideo},
		{name: "matroska", data: tWebM([]byte("matroska"), nil, false, tTracks(1)), mime: "", found: foundMatroska},
		{name: "ebml without doctype", data: append(tEl(ebmlHeaderID, tEl([]byte{0x42, 0x86}, []byte{1})), tCluster...), mime: "", found: foundUnknown},
		{name: "doctype with trailing NULs", data: tWebM([]byte("webm\x00\x00"), nil, false, tTracks(1)), mime: videoMIMEWebM, found: ""},
		{name: "void and crc header children", data: tWebM([]byte("webm"), append(tEl([]byte{0xEC}, []byte{0, 0}), tEl([]byte{0xBF}, []byte{1, 2, 3, 4})...), false, tTracks(1)), mime: videoMIMEWebM, found: ""},
		{name: "unknown-size segment", data: tWebM([]byte("webm"), nil, true, tTracks(2, 1), tCluster), mime: videoMIMEWebM, found: ""},
		{name: "cluster before tracks", data: tWebM([]byte("webm"), nil, false, tCluster, tTracks(1)), mime: "", found: foundWebMNoVideo},
		{name: "0x00 vint lead byte", data: append(append([]byte{}, ebmlHeaderID...), 0x00, 0x00), mime: "", found: foundUnknown},
		{name: "avi", data: []byte("RIFF\x10\x00\x00\x00AVI LIST\x04\x00\x00\x00"), mime: "", found: foundAVI},
		{name: "png", data: []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}, mime: "", found: foundPicture},
		{name: "empty", data: nil, mime: "", found: foundUnknown},
		{name: "truncated before magic", data: []byte{0x1A, 0x45}, mime: "", found: foundUnknown},
		{name: "box overruns its parent", data: overrun, mime: "", found: foundUnknown},
		{name: "hdlr too short", data: append(tFtyp("isom"), tBox("moov", tBox("trak", tBox("mdia", tBox("hdlr", []byte{0, 0, 0, 0}))))...), mime: "", found: foundUnknown},
		{name: "legacy quicktime wide first", data: append(tBox("wide"), tMoov("vide")...), mime: "", found: foundUnknown},
		{name: "legacy quicktime mdat first", data: append(tBox("mdat", []byte{1, 2}), tMoov("vide")...), mime: "", found: foundUnknown},
	}
}

// TestSniffVideoMatrix is the round-099 witness for spec FR-002 / FR-003 / EC-002 /
// EC-003 / EC-008 / EC-009 (ADR 0069 D5/D6): an MP4 is recognised by its VIDEO
// TRACK (any brand, moov anywhere, every box-size form) and a WebM by its DocType
// AND a video track; everything else is refused with the right closed-set label.
// The REAL encoder rows are what a parser reading the wrong hdlr offset cannot pass.
func TestSniffVideoMatrix(t *testing.T) {
	for _, c := range sniffMatrix(t) {
		mime, found := sniffVideo(c.data)
		if mime != c.mime || found != c.found {
			t.Errorf("sniff %q: got (mime %q, found %q), want (mime %q, found %q)", c.name, mime, found, c.mime, c.found)
		}
	}
}

// sparseFile writes head at the start of a file extended (sparsely) to size.
func sparseFile(t *testing.T, head []byte, size int64) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "v.bin")
	if err := os.WriteFile(p, head, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(p, size); err != nil {
		t.Fatal(err)
	}
	return p
}

func readVideoArgs(path string) string {
	b, _ := json.Marshal(map[string]string{"filepath": path, "reason": "watch"})
	return string(b)
}

func execVideo(t *testing.T, ceiling int, path string) (string, []domaintools.MediaPart, error) {
	t.Helper()
	return NewReadVideoTool(ceiling).(domaintools.MediaTool).ExecuteMedia(context.Background(), readVideoArgs(path), 0)
}

// TestReadVideoCeilingIsInclusivePerFamilyAndWinsOverKind is the round-099
// witness for spec EC-001 / EC-010 / FR-005 / FR-010 (ADR 0069 D4/D6, R-3): each
// family's ceiling admits a file of exactly N MiB and refuses N MiB + 1 naming N;
// a file both too large and not a video gets the SIZE refusal.
func TestReadVideoCeilingIsInclusivePerFamilyAndWinsOverKind(t *testing.T) {
	head := append(tFtyp("isom"), tMoov("vide")...)
	// The figures are LITERALS (R-3 names them), not read back from the table —
	// a pin that derived N from MediaCeilingForFamily could not see the table change.
	for _, c := range []struct {
		family string
		n      int
	}{{"openai", 32}, {"gemini", 14}} {
		family, n := c.family, c.n
		ceiling := MediaCeilingForFamily(family)
		if ceiling != n<<20 {
			t.Errorf("R-3 %s: the ceiling is %d bytes, want exactly %d MiB", family, ceiling, n)
			continue
		}
		text, media, err := execVideo(t, ceiling, sparseFile(t, head, int64(ceiling)))
		if err != nil || len(media) != 1 || len(media[0].Data) != ceiling {
			t.Errorf("EC-001 %s: a file of exactly %d MiB must be accepted whole, got %q (%d media, err %v)", family, n, text, len(media), err)
		}
		text, media, _ = execVideo(t, ceiling, sparseFile(t, head, int64(ceiling)+1))
		if len(media) != 0 || !strings.Contains(text, "too large") || !strings.Contains(text, " "+strconv.Itoa(n)+" MiB") {
			t.Errorf("EC-001/R-3 %s: %d MiB + 1 byte must be refused naming %d MiB, got %q", family, n, n, text)
		}
	}
	mkv := tWebM([]byte("matroska"), nil, false, tTracks(1))
	text, _, _ := execVideo(t, MediaCeilingForFamily("openai"), sparseFile(t, mkv, 40<<20))
	if !strings.Contains(text, "too large") {
		t.Errorf("EC-010: a 40 MiB Matroska file must get the SIZE refusal, got %q", text)
	}
}

// TestReadVideoResourceContract is the round-099 witness for spec FR-001 / I-3:
// read_video declares the reader-class default timeout (30 s) in its contract and
// schema, and at an expired deadline returns the nil-error "stopped" result.
func TestReadVideoResourceContract(t *testing.T) {
	tl := NewReadVideoTool(0)
	if got := tl.Contract().DefaultTimeout; got != 30*time.Second {
		t.Errorf("FR-001: read_video default timeout = %v, want the 30 s reader default", got)
	}
	if !strings.Contains(string(tl.Parameters()), "default 30.") {
		t.Errorf("FR-001: the schema must advertise the 30 s default: %s", tl.Parameters())
	}
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	text, media, err := tl.(domaintools.MediaTool).ExecuteMedia(ctx, readVideoArgs("/nonexistent"), 0)
	if err != nil || text != timeoutMarker || media != nil {
		t.Errorf("FR-001/I-3: at an expired deadline read_video must return the nil-error timeout result, got %q, %v, %v", text, media, err)
	}
}

// TestReadVideoReadsAnyPathAndAttachesTheFileItself is the round-099 witness for
// spec I-2 (no path boundary — ADR 0061) and I-5 (the attached bytes are the
// file's own bytes): an absolute path outside the working directory is read, and
// the media's Data equals the file byte for byte.
func TestReadVideoReadsAnyPathAndAttachesTheFileItself(t *testing.T) {
	data := append(append(tFtyp("isom"), tMoov("vide")...), tBox("mdat", []byte("frames-payload"))...)
	p := filepath.Join(t.TempDir(), "outside.mp4")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	text, media, err := execVideo(t, 0, p)
	if err != nil || len(media) != 1 {
		t.Fatalf("I-2: an absolute path outside the working directory must be read, got %q (%d media, err %v)", text, len(media), err)
	}
	if media[0].MIMEType != videoMIMEMP4 || !bytes.Equal(media[0].Data, data) {
		t.Errorf("I-5: the attached bytes must be the file's own bytes (%d) as video/mp4, got %d bytes as %q", len(data), len(media[0].Data), media[0].MIMEType)
	}
}

// TestReadVideoKindComesFromContentNotName is the round-099 witness for "the kind
// comes from the file's content, never its name" on BOTH formats (PR #213
// review): WebM bytes under a `.mp4` name are WebM, MP4 bytes under `.webm` MP4.
func TestReadVideoKindComesFromContentNotName(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		name string
		data []byte
		mime string
	}{
		{name: "looks.mp4", data: tWebM([]byte("webm"), nil, false, tTracks(1)), mime: videoMIMEWebM},
		{name: "looks.webm", data: append(tFtyp("isom"), tMoov("vide")...), mime: videoMIMEMP4},
	} {
		p := filepath.Join(dir, c.name)
		if err := os.WriteFile(p, c.data, 0o644); err != nil {
			t.Fatal(err)
		}
		text, media, err := execVideo(t, 0, p)
		if err != nil || len(media) != 1 || media[0].MIMEType != c.mime {
			t.Errorf("FR-002: %s must be read as %s from its content, got %q (%d media, err %v)", c.name, c.mime, text, len(media), err)
		}
	}
}

// TestReadVideoDanglingPathIsALoudError covers spec EC-004's "unreadable" class
// in a way no privilege can bypass: a dangling symlink cannot be opened, even as
// root, so read_video returns a loud recoverable error with no media.
func TestReadVideoDanglingPathIsALoudError(t *testing.T) {
	p := filepath.Join(t.TempDir(), "dangling.mp4")
	if err := os.Symlink(filepath.Join(t.TempDir(), "missing.mp4"), p); err != nil {
		t.Fatal(err)
	}
	_, media, err := execVideo(t, 0, p)
	if err == nil || media != nil || !strings.Contains(err.Error(), "read_video") {
		t.Errorf("EC-004: an unopenable path must be a loud read_video error with no media, got err %v, %d media", err, len(media))
	}
}

// TestReadVideoUnreadableFileIsALoudError covers spec EC-004's "unreadable" row:
// a file the process cannot read returns a loud recoverable error, no media.
func TestReadVideoUnreadableFileIsALoudError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads any file; the permission-denied row needs an unprivileged user")
	}
	p := filepath.Join(t.TempDir(), "locked.mp4")
	if err := os.WriteFile(p, append(tFtyp("isom"), tMoov("vide")...), 0o000); err != nil {
		t.Fatal(err)
	}
	_, media, err := execVideo(t, 0, p)
	if err == nil || media != nil || !strings.Contains(err.Error(), "read_video") {
		t.Errorf("EC-004: an unreadable file must be a loud read_video error with no media, got err %v, %d media", err, len(media))
	}
}
