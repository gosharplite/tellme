package tools

import (
	"encoding/binary"
	"testing"
)

// FuzzSniffVideo is the round-099 witness for the walkers' safety rules (research
// Decisions 4/5/11; techstack *Video filesystem tool* row): on ARBITRARY bytes the
// sniff never panics or loops, and always yields exactly one of (MIME, found kind).
// The seed corpus — every sniff-matrix row (real encoder headers + synthetic edge
// cases) plus hostile box sizes — runs under plain `go test`; no gate passes -fuzz.
func FuzzSniffVideo(f *testing.F) {
	for _, c := range sniffMatrix(f) {
		f.Add(c.data)
	}
	// A box whose size (4) is smaller than its own 8-byte header.
	tiny := append(tFtyp("isom"), 0, 0, 0, 4, 'm', 'o', 'o', 'v')
	f.Add(tiny)
	// A largesize box claiming nearly 2^64 bytes.
	huge := append(tFtyp("isom"), 0, 0, 0, 1, 'm', 'o', 'o', 'v', 0, 0, 0, 0, 0, 0, 0, 0)
	binary.BigEndian.PutUint64(huge[len(huge)-8:], 0xFFFFFFFFFFFFFFF0)
	f.Add(huge)
	f.Fuzz(func(t *testing.T, data []byte) {
		mime, found := sniffVideo(data)
		if (mime == "") == (found == "") {
			t.Fatalf("sniffVideo(%x) = (%q, %q): exactly one of mime / found must be set", data, mime, found)
		}
	})
}
