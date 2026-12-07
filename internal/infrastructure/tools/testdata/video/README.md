# Real-encoder video header fixtures (round 099)

Header-only slices of files produced by **ffmpeg** (version in `FFMPEG_VERSION.txt`) from a
1-second synthetic source (`testsrc` / `sine`), used by `read_video`'s sniff unit pins so the
parser is not tested only against fixtures written beside it (PR #213 review item 6; research
Decision 11). Self-generated — no third-party asset. `STREAMS.txt` records `ffprobe`'s view of
each **un-sliced** output.

| File | Source command (see `gen.sh`) | Expected sniff |
| --- | --- | --- |
| `mp4_faststart.mp4.header` | libx264, `-movflags +faststart` (`moov` before `mdat`) | `video/mp4` |
| `mp4_moov_at_end.mp4.header` | libx264, default — top-level order `ftyp` `free` `mdat` `moov` (`moov` **after** `mdat`) | `video/mp4` |
| `audio_first.mp4.header` | AAC + libx264, `-map 1:a -map 0:v` — **two** tracks, the `soun` `trak` listed **before** the `vide` one | `video/mp4` |
| `quicktime.mov.header` | libx264, `-f mov` (brand `qt  `; top-level `ftyp` `wide` `mdat` `moov`; a stand-in for a phone capture) | `video/mp4` |
| `fmp4_init.mp4.header` | libx264, `-movflags frag_keyframe+empty_moov+default_base_moof` (brand `iso5`) | `video/mp4` |
| `audio_only.mp4.header` | AAC, `-f mp4` (brand `isom`, **no video track**) | refused — no video track |
| `audio.m4a.header` | AAC, `-f ipod` (brand `M4A `) | refused — no video track |
| `vp9.webm.header` | VP9 + Opus | `video/webm` |
| `opus_only.webm.header` | Opus only (**no video track**) | refused — no video track |

Slicing (`slice.py`): MP4 family = **every top-level box in its original order**, with each
`mdat` reduced to its 8-byte header (size rewritten to 8, payload dropped) — so `moov`-after-`mdat`
and `wide`/`free` boxes keep their real positions (corrected after the PR #213 review: the first
slicer rebuilt every file as `ftyp` + `moov`, which made the `moov`-at-end row identical in layout
to the faststart one); WebM = the EBML header +
the `Segment` up to its first `Cluster`, with the `Segment` size rewritten to **unknown** (all
value bits set — the form live recorders write) because the slice no longer holds the rest of
the `Segment`. Notable real-world shapes these carry: every file has a second, non-media `hdlr`
(`mdir`, under `moov/udta/meta`), and the QuickTime file a data-reference `hdlr` (`url `, under
`minf`) — only `moov/trak/mdia`'s **direct** `hdlr` names the track.

Regenerate with `sh gen.sh` (needs ffmpeg/ffprobe and python3). **No gate runs it.**
