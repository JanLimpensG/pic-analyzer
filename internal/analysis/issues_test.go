package analysis

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pic-analyzer/internal/metadata"
)

func TestSelectedFolderAndToolFailuresAreReported(t *testing.T) {
	root := t.TempDir()
	reader := fakeReader(func(string, string) (metadata.Observation, error) {
		return metadata.Observation{}, errors.New("metadata tool failed")
	})
	if _, _, err := Scan(context.Background(), filepath.Join(root, "missing"), reader); err == nil {
		t.Fatal("expected an inaccessible selected-folder error")
	}
	if err := os.WriteFile(filepath.Join(root, "image.raf"), []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Scan(context.Background(), root, reader); err == nil || !strings.Contains(err.Error(), "metadata tool failed") {
		t.Fatalf("expected a visible metadata-tool error, got %v", err)
	}
}
