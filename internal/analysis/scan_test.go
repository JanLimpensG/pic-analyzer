package analysis

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"pic-analyzer/internal/metadata"
)

type fakeReader func(string, string) (metadata.Observation, error)

func TestNormalizeCameraManufacturer(t *testing.T) {
	tests := []struct{ input, want string }{
		{"  fujiFILM  ", "Fujifilm"},
		{"SONY", "Sony"},
		{"NIKON CORPORATION", "Nikon"},
		{" lumix ", "Panasonic"},
		{"Panasonic", "Panasonic"},
		{"OLYMPUS IMAGING CORP.", "Olympus"},
		{"OLYMPUS OPTICAL CO.,LTD", "Olympus"},
		{"Not Sony", ""},
		{"", ""},
	}
	for _, tt := range tests {
		if got := normalizeCameraManufacturer(tt.input); got != tt.want {
			t.Errorf("normalizeCameraManufacturer(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func (f fakeReader) Read(_ context.Context, path, format string) (metadata.Observation, error) {
	return f(path, format)
}

type fakeBatchReader struct {
	calls int
}

func (f *fakeBatchReader) Read(_ context.Context, _, _ string) (metadata.Observation, error) {
	return metadata.Observation{}, errors.New("individual reads should not be used")
}

func (f *fakeBatchReader) ReadBatch(_ context.Context, requests []metadata.Request) ([]metadata.ReadResult, error) {
	f.calls++
	results := make([]metadata.ReadResult, len(requests))
	for i, request := range requests {
		results[i].Observation = metadata.Observation{Path: request.Path, Format: request.Format}
	}
	return results, nil
}

func TestScanBatchesMetadataReads(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"one.raf", "two.raf"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	reader := &fakeBatchReader{}
	observations, _, err := Scan(context.Background(), root, reader)
	if err != nil || len(observations) != 2 || reader.calls != 1 {
		t.Fatalf("expected one batch with two observations; got %d calls, %d observations, error %v", reader.calls, len(observations), err)
	}
}

func TestScanReportsProgressForAllCandidates(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 65; i++ {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("%03d.raf", i)), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"unverified.jpg", "unsupported.cr2", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var progress []ScanProgress
	reader := &fakeBatchReader{}
	observations, issues, err := ScanWithProgress(context.Background(), root, reader, func(update ScanProgress) {
		progress = append(progress, update)
	})
	if err != nil || len(observations) != 65 || len(issues) != 2 || reader.calls != 3 {
		t.Fatalf("unexpected scan: %d observations, %d issues, %d calls, error %v", len(observations), len(issues), reader.calls, err)
	}
	want := []ScanProgress{{0, 66}, {32, 66}, {64, 66}, {66, 66}}
	if !reflect.DeepEqual(progress, want) {
		t.Fatalf("progress = %+v, want %+v", progress, want)
	}
}

func TestScanReportsEmptyProgress(t *testing.T) {
	var progress []ScanProgress
	_, _, err := ScanWithProgress(context.Background(), t.TempDir(), &fakeBatchReader{}, func(update ScanProgress) {
		progress = append(progress, update)
	})
	if err != nil || !reflect.DeepEqual(progress, []ScanProgress{{0, 0}}) {
		t.Fatalf("progress = %+v, error %v", progress, err)
	}
}

func TestScanClassifiesImagesAndDescendants(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"one.RAF", "nested/two.JPG", "unknown.jpg", "other.jpeg", "bad.raf", "other.cr2", "notes.txt"} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	reader := fakeReader(func(path, format string) (metadata.Observation, error) {
		name := filepath.Base(path)
		if name == "bad.raf" {
			return metadata.Observation{}, &metadata.FileError{Err: errors.New("unreadable")}
		}
		makeName := "FUJIFILM"
		if name == "unknown.jpg" {
			makeName = ""
		}
		if name == "other.jpeg" {
			makeName = "Other"
		}
		return metadata.Observation{Path: path, Format: format, Manufacturer: makeName}, nil
	})
	observations, issues, err := Scan(context.Background(), root, reader)
	if err != nil {
		t.Fatal(err)
	}
	if len(observations) != 2 || len(issues) != 4 {
		t.Fatalf("got %d observations and %d issues: %+v", len(observations), len(issues), issues)
	}
	for _, kind := range []string{"unverified_jpeg", "unsupported_jpeg", "unreadable_image", "unsupported"} {
		found := false
		for _, issue := range issues {
			found = found || issue.Kind == kind
		}
		if !found {
			t.Errorf("missing issue kind %q", kind)
		}
	}
}

func TestScanDoesNotFollowFolderLinks(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "outside.raf"), []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Skipf("directory links unavailable: %v", err)
	}
	reader := fakeReader(func(path, format string) (metadata.Observation, error) {
		t.Fatalf("followed directory link: %s", path)
		return metadata.Observation{}, nil
	})
	observations, _, err := Scan(context.Background(), root, reader)
	if err != nil || len(observations) != 0 {
		t.Fatalf("unexpected scan result: %v, %v", observations, err)
	}
}

func TestScanSupportsMixedCameraFormats(t *testing.T) {
	tests := []struct {
		name, makeName, format, issue string
	}{
		{"f.RAF", "FUJIFILM", "RAF", ""},
		{"s.ARW", "SONY", "ARW", ""},
		{"n.NEF", "NIKON CORPORATION", "NEF", ""},
		{"n.NRW", "NIKON CORPORATION", "NRW", ""},
		{"p.RW2", "Panasonic", "RW2", ""},
		{"o.ORF", "OLYMPUS IMAGING CORP.", "ORF", ""},
		{"f.jpg", "FUJIFILM", "JPEG", ""},
		{"s.jpg", "SONY", "JPEG", ""},
		{"n.jpg", "NIKON CORPORATION", "JPEG", ""},
		{"p.jpg", "LUMIX", "JPEG", ""},
		{"o.jpg", "OLYMPUS IMAGING CORP.", "JPEG", ""},
		{"missing.orf", "", "ORF", ""},
		{"bad.orf", "SONY", "ORF", "camera_make_mismatch"},
		{"unknown.jpg", "", "JPEG", "unverified_jpeg"},
		{"other.jpg", "Other", "JPEG", "unsupported_jpeg"},
		{"unsupported.cr2", "", "unsupported", "unsupported"},
	}
	root := t.TempDir()
	makes := make(map[string]string)
	for _, tt := range tests {
		if err := os.WriteFile(filepath.Join(root, tt.name), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
		makes[tt.name] = tt.makeName
		if got := imageFormat(filepath.Ext(tt.name)); got != tt.format {
			t.Errorf("%s: format = %q, want %q", tt.name, got, tt.format)
		}
	}
	reader := fakeReader(func(path, format string) (metadata.Observation, error) {
		return metadata.Observation{Path: path, Format: format, Manufacturer: makes[filepath.Base(path)]}, nil
	})
	observations, issues, err := Scan(context.Background(), root, reader)
	if err != nil {
		t.Fatal(err)
	}
	byPath := make(map[string]bool)
	for _, observation := range observations {
		byPath[filepath.Base(observation.Path)] = true
	}
	byIssue := make(map[string]string)
	for _, issue := range issues {
		byIssue[filepath.Base(issue.Path)] = issue.Kind
	}
	for _, tt := range tests {
		if tt.issue == "" && !byPath[tt.name] {
			t.Errorf("%s should be included", tt.name)
		}
		if tt.issue != "" && (byPath[tt.name] || byIssue[tt.name] != tt.issue) {
			t.Errorf("%s: included=%v, issue=%q, want %q", tt.name, byPath[tt.name], byIssue[tt.name], tt.issue)
		}
	}
}
