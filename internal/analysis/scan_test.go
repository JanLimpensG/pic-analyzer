package analysis

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"pic-analyzer/internal/metadata"
)

type fakeReader func(string, string) (metadata.Observation, error)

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
	for _, kind := range []string{"unverified_jpeg", "non_fujifilm_jpeg", "unreadable_image", "unsupported"} {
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
