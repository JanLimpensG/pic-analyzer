package metadata

import (
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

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
	requests := []Request{{Path: `C:\photos\one.raf`, Format: "RAF"}, {Path: `C:\photos\two.jpg`, Format: "JPEG"}}
	raw := []byte(`[{"SourceFile":"C:/photos/two.jpg","Error":"Invalid JPEG"},{"SourceFile":"C:/photos/one.raf","FileType":"RAF","FNumber":4}]`)
	results, err := decodeBatch(requests, raw)
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Observation.Aperture == nil || *results[0].Observation.Aperture != 4 {
		t.Fatalf("RAF result was not matched: %+v", results[0])
	}
	var fileErr *FileError
	if !errors.As(results[1].Err, &fileErr) {
		t.Fatalf("expected an image-specific error: %v", results[1].Err)
	}
}

func TestReadArgumentsAreReadOnly(t *testing.T) {
	args := readArguments()
	if len(args) < 4 || !reflect.DeepEqual(args[:2], []string{"-config", ""}) || !reflect.DeepEqual(args[len(args)-2:], []string{"-@", "-"}) {
		t.Fatalf("unexpected arguments: %q", args)
	}
	for _, arg := range args {
		if strings.Contains(arg, "=") && arg != "filename=UTF8" {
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
