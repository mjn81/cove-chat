package api

import (
	"bytes"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestLastPacketEnd(t *testing.T) {
	for name, tc := range map[string]struct {
		in   string
		want float64
	}{
		"empty":                   {"", 0},
		"not available":           {"N/A,N/A\nN/A,N/A\n", 0},
		"pts and duration":        {"0.000000,0.033000\n0.033000,0.033000\n0.066000,0.034000\n", 0.1},
		"out of order (b-frames)": {"0.100000,0.033000\n0.033000,0.033000\n0.066000,0.033000\n", 0.133},
		"no duration":             {"0.000000,N/A\n2.500000,N/A\n", 2.5},
		"mixed streams":           {"0.000000,0.020000\n4.980000,0.020000\n1.000000,N/A\n", 5.0},
		"garbage lines":           {"abc\n,\n-1.0,0.1\n1.5,0.5\n", 2.0},
	} {
		if got := lastPacketEnd(tc.in); math.Abs(got-tc.want) > 1e-6 {
			t.Errorf("%s: lastPacketEnd = %v, want %v", name, got, tc.want)
		}
	}
}

// A browser's MediaRecorder writes WebM as a stream: no duration in the header and no cues, so
// format.duration is "N/A". The length must still be found, or the video length limit could be skipped.
func TestGetVideoDurationHeaderlessWebM(t *testing.T) {
	for _, bin := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skipf("%s is not installed", bin)
		}
	}
	dir := t.TempDir()

	// Writing to a pipe makes ffmpeg's WebM muxer unable to seek back, which is exactly the recorder's output.
	var out bytes.Buffer
	cmd := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc=duration=3:size=160x120:rate=15",
		"-c:v", "libvpx", "-b:v", "200k", "-f", "webm", "pipe:1")
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Skipf("ffmpeg cannot encode VP8 here: %v", err)
	}
	headerless := filepath.Join(dir, "recording.webm")
	if err := os.WriteFile(headerless, out.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	if d, err := probeFormatDuration(headerless); err == nil && d > 0 {
		t.Skipf("this ffmpeg wrote a duration into the stream (%v s); the case under test does not occur", d)
	}
	d, err := getVideoDuration(headerless)
	if err != nil {
		t.Fatalf("getVideoDuration: %v", err)
	}
	if d < 2.8 || d > 3.3 {
		t.Fatalf("duration = %v, want about 3 s", d)
	}
}

func TestGetVideoDurationRefusesAFileWithNoLength(t *testing.T) {
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe is not installed")
	}
	junk := filepath.Join(t.TempDir(), "junk.webm")
	if err := os.WriteFile(junk, bytes.Repeat([]byte{0x1a, 0x45, 0xdf, 0xa3, 0x00}, 200), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := getVideoDuration(junk); !errors.Is(err, errVideoUnreadable) {
		t.Fatalf("err = %v, want errVideoUnreadable", err)
	}
}
