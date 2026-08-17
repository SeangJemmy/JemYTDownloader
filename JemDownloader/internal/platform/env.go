package platform

import (
	"os"
	"os/exec"
)

// ForceUTF8Env makes sure a launched subprocess's I/O is UTF-8, even when
// its stdout/stderr are piped rather than attached to a real console.
//
// This specifically works around a real bug hit in practice: yt-dlp
// (Python) defaults its console encoding based on the OS locale, and on
// Windows that is often NOT UTF-8. When yt-dlp's output is piped (as ours
// always is, to parse progress/results), non-ASCII text — e.g. a Khmer
// video title — gets silently mangled/dropped in what we read back, even
// though the actual file yt-dlp writes to disk has the correct Unicode
// name (file I/O isn't subject to the same console-encoding boundary).
// That mismatch broke the "final file path" we capture from yt-dlp's
// output for such titles, so a later ffprobe/ffmpeg call on that (wrong)
// path failed with "No such file or directory".
//
// Setting PYTHONUTF8/PYTHONIOENCODING is harmless for non-Python
// subprocesses (e.g. ffmpeg/ffprobe), so this can be applied universally.
func ForceUTF8Env(cmd *exec.Cmd) {
	cmd.Env = append(os.Environ(),
		"PYTHONUTF8=1",
		"PYTHONIOENCODING=UTF-8",
	)
}
