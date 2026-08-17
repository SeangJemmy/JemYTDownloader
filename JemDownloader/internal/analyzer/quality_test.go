package analyzer

import (
	"reflect"
	"testing"
)

func TestNormalizeQualities(t *testing.T) {
	formats := []FormatInfo{
		{Height: 2160, VCodec: "vp9"},
		{Height: 2160, VCodec: "vp9"},
		{Height: 1080, VCodec: "avc1"},
		{Height: 1080, VCodec: "avc1"},
		{Height: 720, VCodec: "avc1"},
		{Height: 0, VCodec: "avc1"},
		{Height: 480, VCodec: "avc1"},
		{Height: 1080, VCodec: "none"}, // audio-only format at "1080" tbr bucket, must be excluded
	}

	got := NormalizeQualities(formats)

	want := []Quality{
		{Height: 0, Label: "Best"},
		{Height: 2160, Label: "2160p · 4K"},
		{Height: 1080, Label: "1080p · Full HD"},
		{Height: 720, Label: "720p · HD"},
		{Height: 480, Label: "480p"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NormalizeQualities() = %+v, want %+v", got, want)
	}
}

func TestNormalizeQualitiesEmpty(t *testing.T) {
	got := NormalizeQualities(nil)
	want := []Quality{{Height: 0, Label: "Best"}}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NormalizeQualities(nil) = %+v, want %+v", got, want)
	}
}

func TestNormalizeQualitiesUnknownHeight(t *testing.T) {
	formats := []FormatInfo{{Height: 540, VCodec: "avc1"}}
	got := NormalizeQualities(formats)

	want := []Quality{
		{Height: 0, Label: "Best"},
		{Height: 540, Label: "540p"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NormalizeQualities() = %+v, want %+v", got, want)
	}
}
