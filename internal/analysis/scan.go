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

// ScanProgress counts candidate files whose metadata has been checked.
type ScanProgress struct {
	Completed int `json:"completed"`
	Total     int `json:"total"`
}

// normalizeCameraManufacturer maps recognized recorded makes to their display names.
func normalizeCameraManufacturer(makeName string) string {
	switch strings.ToUpper(strings.TrimSpace(makeName)) {
	case "FUJIFILM", "FUJIFILM CORPORATION":
		return "Fujifilm"
	case "SONY", "SONY CORPORATION":
		return "Sony"
	case "NIKON", "NIKON CORPORATION":
		return "Nikon"
	case "PANASONIC", "PANASONIC CORPORATION", "LUMIX":
		return "Panasonic"
	case "OLYMPUS", "OLYMPUS IMAGING CORP.", "OLYMPUS CORPORATION",
		"OLYMPUS OPTICAL CO.,LTD", "OLYMPUS OPTICAL CO., LTD":
		return "Olympus"
	default:
		return ""
	}
}

// Scan inspects eligible images and reports skipped items in a local folder tree.
// A selected-root failure or a metadata-tool failure stops the analysis.
func Scan(ctx context.Context, root string, reader MetadataReader) ([]metadata.Observation, []Issue, error) {
	return ScanWithProgress(ctx, root, reader, nil)
}

// ScanWithProgress reports candidate-file counts after discovery and each metadata batch.
func ScanWithProgress(ctx context.Context, root string, reader MetadataReader, report func(ScanProgress)) ([]metadata.Observation, []Issue, error) {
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
	if report != nil {
		report(ScanProgress{Total: len(requests)})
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
			recordedMake := strings.TrimSpace(obs.Manufacturer)
			cameraMake := normalizeCameraManufacturer(recordedMake)
			if request.Format == "JPEG" && recordedMake == "" {
				issues = append(issues, Issue{Path: request.Path, Kind: "unverified_jpeg", Message: "Camera manufacturer is missing"})
				continue
			}
			if request.Format == "JPEG" && cameraMake == "" {
				issues = append(issues, Issue{Path: request.Path, Kind: "unsupported_jpeg", Message: "Camera manufacturer is not supported"})
				continue
			}
			if expected := rawCameraManufacturer(request.Format); expected != "" && recordedMake != "" && cameraMake != expected {
				issues = append(issues, Issue{Path: request.Path, Kind: "camera_make_mismatch", Message: "Camera manufacturer does not match the RAW format"})
				continue
			}
			obs.Manufacturer = cameraMake
			observations = append(observations, obs)
		}
		start = end
		if report != nil {
			report(ScanProgress{Completed: start, Total: len(requests)})
		}
	}
	return observations, issues, nil
}

// rawCameraManufacturer identifies the expected manufacturer for a supported RAW type.
func rawCameraManufacturer(format string) string {
	switch format {
	case "RAF":
		return "Fujifilm"
	case "ARW":
		return "Sony"
	case "NEF", "NRW":
		return "Nikon"
	case "RW2":
		return "Panasonic"
	case "ORF":
		return "Olympus"
	default:
		return ""
	}
}

// imageFormat classifies recognized extensions without inspecting their contents.
func imageFormat(ext string) string {
	switch strings.ToLower(ext) {
	case ".raf", ".arw", ".nef", ".nrw", ".rw2", ".orf":
		return strings.ToUpper(strings.TrimPrefix(ext, "."))
	case ".jpg", ".jpeg":
		return "JPEG"
	case ".3fr", ".cr2", ".cr3", ".dng", ".pef",
		".raw", ".srw", ".tif", ".tiff", ".png", ".heic", ".webp", ".gif", ".bmp":
		return "unsupported"
	default:
		return ""
	}
}
