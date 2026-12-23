package analysis

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"pic-analyzer/internal/metadata"
)

// MetadataReader reads one image without modifying it.
type MetadataReader interface {
	Read(context.Context, string, string) (metadata.Observation, error)
}

// batchMetadataReader permits fewer metadata-tool processes for large collections.
type batchMetadataReader interface {
	ReadBatch(context.Context, []metadata.Request) ([]metadata.ReadResult, error)
}

// Scan inspects eligible images and reports skipped items in a local folder tree.
// A selected-root failure or a metadata-tool failure stops the analysis.
func Scan(ctx context.Context, root string, reader MetadataReader) ([]metadata.Observation, []Issue, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, nil, fmt.Errorf("resolve selected folder: %w", err)
	}
	info, err := os.Lstat(root)
	if err != nil {
		return nil, nil, fmt.Errorf("access selected folder: %w", err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, nil, fmt.Errorf("selected path is not a non-link folder: %s", root)
	}
	observations := make([]metadata.Observation, 0)
	issues := make([]Issue, 0)
	requests := make([]metadata.Request, 0)
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if walkErr != nil {
			if path == root {
				return fmt.Errorf("read selected folder: %w", walkErr)
			}
			issues = append(issues, Issue{Path: path, Kind: "inaccessible_folder", Message: walkErr.Error()})
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 || entry.IsDir() {
			return nil
		}
		format := imageFormat(filepath.Ext(path))
		if format == "" {
			return nil
		}
		if format == "unsupported" {
			issues = append(issues, Issue{Path: path, Kind: "unsupported", Message: "Unsupported image format"})
			return nil
		}
		requests = append(requests, metadata.Request{Path: path, Format: format})
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	for start := 0; start < len(requests); {
		end := start + 32
		if end > len(requests) {
			end = len(requests)
		}
		batch := requests[start:end]
		results := make([]metadata.ReadResult, len(batch))
		if batchReader, ok := reader.(batchMetadataReader); ok {
			results, err = batchReader.ReadBatch(ctx, batch)
			if err != nil {
				return nil, nil, fmt.Errorf("read metadata: %w", err)
			}
			if len(results) != len(batch) {
				return nil, nil, errors.New("metadata reader returned an unexpected number of results")
			}
		} else {
			for i, request := range batch {
				results[i].Observation, results[i].Err = reader.Read(ctx, request.Path, request.Format)
			}
		}
		for i, result := range results {
			request := batch[i]
			if result.Err != nil {
				var fileErr *metadata.FileError
				if !errors.As(result.Err, &fileErr) {
					return nil, nil, fmt.Errorf("read metadata: %w", result.Err)
				}
				issues = append(issues, Issue{Path: request.Path, Kind: "unreadable_image", Message: fileErr.Error()})
				continue
			}
			obs := result.Observation
			if request.Format == "JPEG" && strings.TrimSpace(obs.Manufacturer) == "" {
				issues = append(issues, Issue{Path: request.Path, Kind: "unverified_jpeg", Message: "Camera manufacturer is missing"})
				continue
			}
			if request.Format == "JPEG" && !strings.EqualFold(strings.TrimSpace(obs.Manufacturer), "FUJIFILM") {
				issues = append(issues, Issue{Path: request.Path, Kind: "non_fujifilm_jpeg", Message: "Camera manufacturer is not Fujifilm"})
				continue
			}
			observations = append(observations, obs)
		}
		start = end
	}
	return observations, issues, nil
}

// imageFormat classifies recognized extensions without inspecting their contents.
func imageFormat(ext string) string {
	switch strings.ToLower(ext) {
	case ".raf":
		return "RAF"
	case ".jpg", ".jpeg":
		return "JPEG"
	case ".3fr", ".arw", ".cr2", ".cr3", ".dng", ".nef", ".nrw", ".orf", ".pef",
		".raw", ".rw2", ".srw", ".tif", ".tiff", ".png", ".heic", ".webp", ".gif", ".bmp":
		return "unsupported"
	default:
		return ""
	}
}
