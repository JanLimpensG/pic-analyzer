package metadata

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestEmbeddedRatingSources(t *testing.T) {
	tests := []struct {
		name, record string
		state        RatingState
		stars        int
	}{
		{"missing", `{}`, RatingUnrated, 0},
		{"zero", `{"XMP-xmp:Rating":{"val":0}}`, RatingUnrated, 0},
		{"five", `{"XMP-xmp:Rating":{"val":5}}`, RatingRated, 5},
		{"sony", `{"Sony:Rating":{"val":2}}`, RatingRated, 2},
		{"fuji zero", `{"FujiFilm:Rating":{"val":0}}`, RatingUnrated, 0},
		{"fuji stars", `{"FujiFilm:Rating":{"val":3}}`, RatingRated, 3},
		{"ignored exif", `{"IFD0:Rating":{"val":5}}`, RatingUnrated, 0},
		{"ignored nikon", `{"Nikon:Rating":{"val":4}}`, RatingUnrated, 0},
		{"ignored exif with xmp", `{"IFD0:Rating":{"val":5},"XMP-xmp:Rating":{"val":2}}`, RatingRated, 2},
		{"unverified source", `{"Other:Rating":{"val":2}}`, RatingInvalid, 0},
		{"xmp overrides camera", `{"Sony:Rating":{"val":0},"XMP-xmp:Copy1:Rating":{"val":4}}`, RatingRated, 4},
		{"duplicate agreement", `{"XMP-xmp:Rating":{"val":2},"XMP-xmp:Copy1:Rating":{"val":2}}`, RatingRated, 2},
		{"duplicate conflict", `{"XMP-xmp:Rating":{"val":2},"XMP-xmp:Copy1:Rating":{"val":3}}`, RatingInvalid, 0},
		{"invalid xmp not rescued", `{"Sony:Rating":{"val":2},"XMP-xmp:Rating":{"val":-1}}`, RatingInvalid, 0},
		{"fraction", `{"XMP-xmp:Rating":{"val":2.5}}`, RatingInvalid, 0},
		{"malformed", `{"XMP-xmp:Rating":{"val":"bad"}}`, RatingInvalid, 0},
		{"null", `{"XMP-xmp:Rating":{"val":null}}`, RatingInvalid, 0},
		{"unreadable warning", `{"ExifTool:Warning":{"val":"Error reading XMP rating"}}`, RatingInvalid, 0},
		{"unreadable xmp", `{"ExifTool:Warning":{"val":"Invalid XMP metadata"}}`, RatingInvalid, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var record map[string]json.RawMessage
			if err := json.Unmarshal([]byte(tt.record), &record); err != nil {
				t.Fatal(err)
			}
			got := decodeRating(record)
			if got.State != tt.state || got.Stars != tt.stars {
				t.Fatalf("rating = %+v, want %s/%d", got, tt.state, tt.stars)
			}
		})
	}
	for stars := 1; stars <= 5; stars++ {
		raw, _ := json.Marshal(stars)
		got := decodeRating(map[string]json.RawMessage{"XMP-xmp:Rating": raw})
		if got.State != RatingRated || got.Stars != stars {
			t.Fatalf("rating %d = %+v", stars, got)
		}
	}
}

func TestRatingReadArgumentsAreReadOnly(t *testing.T) {
	args := ratingReadArguments()
	if !reflect.DeepEqual(args[:2], []string{"-config", ""}) ||
		!reflect.DeepEqual(args[len(args)-2:], []string{"-@", "-"}) {
		t.Fatalf("unexpected rating arguments: %q", args)
	}
	for _, required := range []string{"-n", "-l", "-a", "-G1:4", "-Rating"} {
		found := false
		for _, arg := range args {
			found = found || arg == required
		}
		if !found {
			t.Errorf("missing argument %s", required)
		}
	}
	for _, arg := range args {
		if strings.Contains(arg, "=") && arg != "filename=UTF8" && arg != "SaveBin=1" {
			t.Fatalf("unexpected assignment in rating arguments: %q", arg)
		}
	}
}

func TestDecodeMetadata(t *testing.T) {
	raw := []byte(`[{"FileType":"JPEG","Make":" FUJIFILM ","Model":"X-T5","LensModel":"XF 35mm","FNumber":2.8,"FocalLength":35,"ISO":400,"ExposureTime":0.008,"DateTimeOriginal":"2024:07:03 14:30:00"}]`)
	got, err := decode("photo.jpg", "JPEG", raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.Manufacturer != "FUJIFILM" || got.Camera != "X-T5" || got.Lens != "XF 35mm" || got.CaptureMonth != "2024-07" {
		t.Fatalf("unexpected metadata: %+v", got)
	}
	if got.Aperture == nil || *got.Aperture != 2.8 || got.ShutterSpeed == nil || *got.ShutterSpeed != 0.008 {
		t.Fatalf("unexpected numeric metadata: %+v", got)
	}
}

func TestDecodeStructuredRationalExposure(t *testing.T) {
	raw := []byte(`[{"SourceFile":"C:/photos/one.jpg","FileType":{"val":"JPEG"},"Make":{"val":"FUJIFILM"},"ExposureTime":{"val":0.01666666667,"rat":"1/60"}}]`)
	results, err := decodeBatch([]Request{{Path: `C:\photos\one.jpg`, Format: "JPEG"}}, raw)
	if err != nil {
		t.Fatal(err)
	}
	got := results[0].Observation
	if got.Manufacturer != "FUJIFILM" || got.ShutterSpeed == nil || *got.ShutterSpeed != 1.0/60 {
		t.Fatalf("structured rational metadata was not preserved: %+v", got)
	}
}

func TestDecodeInvalidRationalExposureIsUnknown(t *testing.T) {
	raw := []byte(`[{"FileType":{"val":"JPEG"},"ExposureTime":{"val":0.016,"rat":"1/0"}}]`)
	got, err := decode("photo.jpg", "JPEG", raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.ShutterSpeed != nil {
		t.Fatalf("invalid rational exposure should be unknown: %+v", got)
	}
}

func TestDecodeLensManufacturer(t *testing.T) {
	for _, tt := range []struct {
		raw  string
		want string
	}{
		{`[{"FileType":{"val":"JPEG"},"Make":{"val":"SONY"},"LensMake":{"val":"Sigma"},"LensModel":{"val":"35mm"}}]`, "Sigma"},
		{`[{"FileType":{"val":"JPEG"},"Make":{"val":"SONY"},"LensModel":{"val":"35mm"}}]`, ""},
	} {
		observation, err := decode("photo.jpg", "JPEG", []byte(tt.raw))
		if err != nil {
			t.Fatal(err)
		}
		if observation.LensManufacturer != tt.want {
			t.Errorf("lens make = %q, want %q", observation.LensManufacturer, tt.want)
		}
	}
}

func TestDecodeMissingAndInvalidValues(t *testing.T) {
	raw := []byte(`[{"FileType":"RAF","FNumber":0,"ISO":-1,"DateTimeOriginal":"2024:15:50 00:00:00"}]`)
	got, err := decode("photo.raf", "RAF", raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.Aperture != nil || got.ISO != nil || got.CaptureMonth != "" || got.Lens != "" {
		t.Fatalf("invalid or absent values should remain unknown: %+v", got)
	}
}

func TestDecodeBatchMatchesFilesAndReportsUnreadableImages(t *testing.T) {
	requests := []Request{{Path: `C:\photos\one.raf`, Format: "RAF"}, {Path: `C:\photos\two.jpg`, Format: "JPEG"}, {Path: `C:\photos\bad.jpg`, Format: "JPEG"}}
	raw := []byte(`[{"SourceFile":"C:/photos/bad.jpg","Error":{"val":"Invalid JPEG"}},{"SourceFile":"C:/photos/two.jpg","FileType":{"val":"JPEG"},"ExposureTime":{"val":0.01666666667,"rat":"1/60"}},{"SourceFile":"C:/photos/one.raf","FileType":{"val":"RAF"},"FNumber":{"val":4}}]`)
	results, err := decodeBatch(requests, raw)
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Observation.Aperture == nil || *results[0].Observation.Aperture != 4 {
		t.Fatalf("RAF result was not matched: %+v", results[0])
	}
	if results[1].Observation.ShutterSpeed == nil || *results[1].Observation.ShutterSpeed != 1.0/60 {
		t.Fatalf("JPEG result was not matched: %+v", results[1])
	}
	var fileErr *FileError
	if !errors.As(results[2].Err, &fileErr) {
		t.Fatalf("expected an image-specific error: %v", results[2].Err)
	}
}

func TestDecodeRejectsMismatchedActualFormat(t *testing.T) {
	for _, format := range []string{"RAF", "ARW", "NEF", "NRW", "RW2", "ORF", "JPEG"} {
		raw := []byte(`[{"FileType":{"val":"` + format + `"}}]`)
		if _, err := decode("photo", format, raw); err != nil {
			t.Errorf("%s should be accepted: %v", format, err)
		}
		_, err := decode("photo", "JPEG", raw)
		var fileErr *FileError
		if format != "JPEG" && !errors.As(err, &fileErr) {
			t.Errorf("%s as JPEG should be a file error: %v", format, err)
		}
	}
}

func TestReadArgumentsAreReadOnly(t *testing.T) {
	args := readArguments()
	if len(args) < 4 || !reflect.DeepEqual(args[:2], []string{"-config", ""}) || !reflect.DeepEqual(args[len(args)-2:], []string{"-@", "-"}) {
		t.Fatalf("unexpected arguments: %q", args)
	}
	for _, arg := range args {
		if strings.Contains(arg, "=") && arg != "filename=UTF8" && arg != "SaveBin=1" {
			t.Fatalf("unexpected assignment in read-only arguments: %q", arg)
		}
	}
}

func TestRejectsUnsafeArgumentFilePaths(t *testing.T) {
	_, err := (&Reader{executable: "unused"}).ReadBatch(context.Background(), []Request{{Path: "bad\n-overwrite_original", Format: "RAF"}})
	if err == nil {
		t.Fatal("expected an error for a newline in a path")
	}
}

func TestMissingExifToolIsReported(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := NewReader(); err == nil {
		t.Fatal("expected an error when ExifTool is unavailable")
	}
}

func TestFailedExifToolIsReported(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	_, err = (&Reader{executable: executable}).Read(context.Background(), "image.raf", "RAF")
	var fileErr *FileError
	if err == nil || errors.As(err, &fileErr) {
		t.Fatalf("expected a tool failure, not an image failure: %v", err)
	}
}
