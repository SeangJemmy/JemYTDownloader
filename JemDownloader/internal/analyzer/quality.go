package analyzer

import "sort"

// playlistQualityLadder is the fixed set of quality choices shown for
// playlists, where different entries can have different max resolutions so
// per-format detection doesn't apply (see spec section 13).
var playlistQualityLadder = []Quality{
	{Height: 0, Label: "Best available"},
	{Height: 2160, Label: "Up to 2160p"},
	{Height: 1440, Label: "Up to 1440p"},
	{Height: 1080, Label: "Up to 1080p"},
	{Height: 720, Label: "Up to 720p"},
	{Height: 480, Label: "Up to 480p"},
}

func PlaylistQualityLadder() []Quality {
	out := make([]Quality, len(playlistQualityLadder))
	copy(out, playlistQualityLadder)
	return out
}

// heightLabels maps a known height to its friendly display label.
var heightLabels = map[int]string{
	2160: "2160p · 4K",
	1440: "1440p · 2K",
	1080: "1080p · Full HD",
	720:  "720p · HD",
	480:  "480p",
	360:  "360p",
	240:  "240p",
	144:  "144p",
}

func labelForHeight(height int) string {
	if label, ok := heightLabels[height]; ok {
		return label
	}
	return fmtHeight(height)
}

func fmtHeight(height int) string {
	// Fallback for resolutions not in the known table (e.g. 540p).
	digits := []byte{}
	n := height
	if n == 0 {
		return "0p"
	}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits) + "p"
}

// NormalizeQualities takes raw format heights (which may contain zeros,
// duplicates, and unsorted values) and returns a deduplicated,
// descending-sorted list of friendly quality options, prefixed with "Best".
func NormalizeQualities(formats []FormatInfo) []Quality {
	seen := map[int]bool{}
	var heights []int

	for _, f := range formats {
		if f.Height <= 0 {
			continue
		}
		// Video-capable only: a format with vcodec "none" is audio-only.
		if f.VCodec == "none" {
			continue
		}
		if !seen[f.Height] {
			seen[f.Height] = true
			heights = append(heights, f.Height)
		}
	}

	sort.Sort(sort.Reverse(sort.IntSlice(heights)))

	qualities := make([]Quality, 0, len(heights)+1)
	qualities = append(qualities, Quality{Height: 0, Label: "Best"})
	for _, h := range heights {
		qualities = append(qualities, Quality{Height: h, Label: labelForHeight(h)})
	}

	return qualities
}
