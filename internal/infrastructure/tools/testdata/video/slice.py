"""Header-only slicer for gen.sh (dev-only; never run by a gate)."""
import struct
import sys

CAP = 16 * 1024


def mp4(data):
    """Every top-level box IN ITS ORIGINAL ORDER; an `mdat` box keeps only its
    8-byte header with the size rewritten to 8 (payload dropped), so a
    moov-after-mdat file keeps that layout."""
    out, off = b"", 0
    while off + 8 <= len(data):
        size, kind = struct.unpack(">I4s", data[off:off + 8])
        if size == 1:
            size = struct.unpack(">Q", data[off + 8:off + 16])[0]
        elif size == 0:
            size = len(data) - off
        if kind == b"mdat":
            out += struct.pack(">I4s", 8, b"mdat")
        else:
            out += data[off:off + size]
        off += size
    if not out.startswith(data[:4] + b"ftyp") and data[4:8] == b"ftyp":
        raise SystemExit("ftyp lost")
    return out


def vint(data, off):
    """Length in bytes of the EBML vint whose first byte is at off."""
    return 9 - data[off].bit_length()


def webm(data):
    # EBML header element
    idlen = 4
    szlen = vint(data, idlen)
    hsize = int.from_bytes(data[idlen:idlen + szlen], "big") & ((1 << (7 * szlen)) - 1)
    header_end = idlen + szlen + hsize
    seg = header_end
    assert data[seg:seg + 4] == b"\x18\x53\x80\x67", "no Segment"
    seg_szlen = vint(data, seg + 4)
    body = seg + 4 + seg_szlen
    cluster = data.find(b"\x1f\x43\xb6\x75", body)
    if cluster < 0:
        raise SystemExit("no Cluster")
    unknown = bytes([0xFF >> (seg_szlen - 1)]) + b"\xff" * (seg_szlen - 1)  # unknown-size vint
    return data[:seg + 4] + unknown + data[body:cluster]


kind, src, dst = sys.argv[1:4]
raw = open(src, "rb").read()
out = mp4(raw) if kind == "mp4" else webm(raw)
if len(out) > CAP:
    raise SystemExit(f"{dst}: {len(out)} bytes > cap {CAP}")
open(dst, "wb").write(out)
