#!/bin/sh
# Regenerates the real-encoder header fixtures for read_video's sniff pins (round 099;
# research Decision 11; tasks.md T002). Dev-only: NO gate runs this script — the committed
# slices are static test inputs. Needs ffmpeg/ffprobe on PATH and python3.
#
# Each output is a HEADER-ONLY slice of a real ffmpeg output (the media payload dropped):
#   MP4 family -> every top-level box in its ORIGINAL order, the `mdat` payload
#                 dropped (its header kept, size rewritten to 8)
#   WebM       -> the EBML header + the `Segment` up to its first `Cluster`, with the
#                 Segment size rewritten to "unknown" (all value bits set) because the
#                 slice no longer holds the rest of the Segment (the live-recorder form)
set -eu
cd "$(dirname "$0")"
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
ff="ffmpeg -hide_banner -loglevel error -y"
V="-f lavfi -i testsrc=duration=1:size=160x120:rate=25"
A="-f lavfi -i sine=frequency=440:duration=1"

ffmpeg -hide_banner -version | head -1 > FFMPEG_VERSION.txt

$ff $V -c:v libx264 -pix_fmt yuv420p -movflags +faststart "$work/mp4_faststart.mp4"
$ff $V -c:v libx264 -pix_fmt yuv420p                      "$work/mp4_moov_at_end.mp4"
$ff $V -c:v libx264 -pix_fmt yuv420p -f mov                "$work/quicktime.mov"
$ff $V -c:v libx264 -pix_fmt yuv420p -movflags frag_keyframe+empty_moov+default_base_moof "$work/fmp4_init.mp4"
$ff $A -c:a aac -f mp4                                     "$work/audio_only.mp4"
$ff $V $A -map 1:a -map 0:v -c:v libx264 -pix_fmt yuv420p -c:a aac -movflags +faststart "$work/audio_first.mp4"
$ff $A -c:a aac -f ipod                                    "$work/audio.m4a"
$ff $V $A -c:v libvpx-vp9 -b:v 100k -c:a libopus -shortest "$work/vp9.webm"
$ff $A -c:a libopus                                        "$work/opus_only.webm"

for f in "$work"/*; do
  printf '%s: ' "$(basename "$f")"
  ffprobe -v error -show_entries stream=codec_type -of csv=p=0 "$f" | tr '\n' ' '; echo
done > STREAMS.txt

for f in mp4_faststart.mp4 mp4_moov_at_end.mp4 quicktime.mov fmp4_init.mp4 audio_only.mp4 audio.m4a audio_first.mp4; do
  python3 -I slice.py mp4 "$work/$f" "$f.header"
done
for f in vp9.webm opus_only.webm; do
  python3 -I slice.py webm "$work/$f" "$f.header"
done
ls -l *.header
