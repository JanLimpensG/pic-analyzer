package metadata

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// FileError identifies an image that ExifTool cannot inspect.
type FileError struct {
	Err error
}

// Error returns the image-specific failure.
func (e *FileError) Error() string { return e.Err.Error() }

// Unwrap exposes the underlying image-specific failure.
func (e *FileError) Unwrap() error { return e.Err }

// Reader invokes a local ExifTool executable in read-only mode.
type Reader struct {
	executable string
}

// Request identifies an image and its expected format.
type Request struct {
	Path   string
	Format string
}

// ReadResult contains an observation or an image-specific error.
type ReadResult struct {
	Observation Observation
	Err         error
}

// NewReader locates a bundled executable or one installed on PATH.
func NewReader() (*Reader, error) {
	app, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("locate application executable: %w", err)
	}
	bundled := filepath.Join(filepath.Dir(app), "exiftool.exe")
	if info, err := os.Stat(bundled); err == nil && !info.IsDir() {
		return &Reader{executable: bundled}, nil
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("inspect bundled ExifTool: %w", err)
	}
	path, err := exec.LookPath("exiftool")
	if err != nil {
		return nil, fmt.Errorf("ExifTool is unavailable; install it or place it beside the application: %w", err)
	}
	return &Reader{executable: path}, nil
}

// Read extracts recorded metadata from one image without modifying it.
func (r *Reader) Read(ctx context.Context, path, format string) (Observation, error) {
	results, err := r.ReadBatch(ctx, []Request{{Path: path, Format: format}})
	if err != nil {
		return Observation{}, err
	}
	return results[0].Observation, results[0].Err
}

// ReadBatch reads several images in one process, preserving per-image errors.
func (r *Reader) ReadBatch(ctx context.Context, requests []Request) ([]ReadResult, error) {
	if len(requests) == 0 {
		return []ReadResult{}, nil
	}
	requests = append([]Request(nil), requests...)
	paths := make([]string, len(requests))
	for i, request := range requests {
		if strings.ContainsAny(request.Path, "\r\n\x00") {
			return nil, errors.New("image path contains an unsupported control character")
		}
		absolute, err := filepath.Abs(request.Path)
		if err != nil {
			return nil, fmt.Errorf("resolve image path: %w", err)
		}
		requests[i].Path = absolute
		paths[i] = absolute
	}
	cmd := exec.CommandContext(ctx, r.executable, readArguments()...)
	hideConsole(cmd)
	cmd.Stdin = strings.NewReader(strings.Join(paths, "\n") + "\n")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	results, decodeErr := decodeBatch(requests, stdout.Bytes())
	if decodeErr != nil {
		if runErr != nil {
			return nil, fmt.Errorf("run ExifTool: %w: %s", runErr, strings.TrimSpace(stderr.String()))
		}
		return nil, fmt.Errorf("read ExifTool output: %w", decodeErr)
	}
	if runErr != nil {
		foundFileError := false
		for _, result := range results {
			var fileErr *FileError
			foundFileError = foundFileError || errors.As(result.Err, &fileErr)
		}
		if !foundFileError {
			return nil, fmt.Errorf("run ExifTool: %w: %s", runErr, strings.TrimSpace(stderr.String()))
		}
	}
	return results, nil
}

// readArguments constructs a read-only command with automatic configuration disabled.
func readArguments() []string {
	return []string{
		"-config", "", "-json", "-n", "-l", "-api", "SaveBin=1", "-charset", "filename=UTF8",
		"-FileType", "-Make", "-Model", "-LensMake", "-LensModel", "-FNumber", "-FocalLength",
		"-ISO", "-ExposureTime", "-DateTimeOriginal", "-Error", "-@", "-",
	}
}

// decodeBatch matches tool records to requested paths and preserves image errors.
func decodeBatch(requests []Request, data []byte) ([]ReadResult, error) {
	var records []json.RawMessage
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	byPath := make(map[string]json.RawMessage, len(records))
	for _, raw := range records {
		var record map[string]json.RawMessage
		if err := json.Unmarshal(raw, &record); err != nil {
			return nil, fmt.Errorf("invalid metadata record: %w", err)
		}
		source := textValue(record["SourceFile"])
		if source == "" {
			return nil, errors.New("metadata record is missing its source path")
		}
		key := strings.ToLower(filepath.Clean(source))
		if _, exists := byPath[key]; exists {
			return nil, errors.New("duplicate metadata record")
		}
		byPath[key] = raw
	}
	results := make([]ReadResult, len(requests))
	for i, request := range requests {
		raw, found := byPath[strings.ToLower(filepath.Clean(request.Path))]
		if !found {
			return nil, fmt.Errorf("metadata record missing for %s", request.Path)
		}
		wrapped := append(append([]byte{'['}, raw...), ']')
		results[i].Observation, results[i].Err = decode(request.Path, request.Format, wrapped)
		var fileErr *FileError
		if results[i].Err != nil && !errors.As(results[i].Err, &fileErr) {
			return nil, results[i].Err
		}
	}
	return results, nil
}

// decode maps one tool record to an observation without inferring missing values.
func decode(path, format string, data []byte) (Observation, error) {
	var records []map[string]json.RawMessage
	if err := json.Unmarshal(data, &records); err != nil {
		return Observation{}, fmt.Errorf("invalid JSON: %w", err)
	}
	if len(records) != 1 {
		return Observation{}, fmt.Errorf("expected one metadata record, received %d", len(records))
	}
	record := records[0]
	if message := textValue(record["Error"]); message != "" {
		return Observation{}, &FileError{Err: errors.New(message)}
	}
	if actual := textValue(record["FileType"]); !strings.EqualFold(actual, format) {
		return Observation{}, &FileError{Err: fmt.Errorf("expected %s image, found %q", format, actual)}
	}
	obs := Observation{
		Path:             path,
		Format:           format,
		Manufacturer:     textValue(record["Make"]),
		Camera:           textValue(record["Model"]),
		LensManufacturer: textValue(record["LensMake"]),
		Lens:             textValue(record["LensModel"]),
		Aperture:         positiveNumber(record["FNumber"]),
		FocalLength:      positiveNumber(record["FocalLength"]),
		ISO:              positiveNumber(record["ISO"]),
		ShutterSpeed:     positiveRationalNumber(record["ExposureTime"]),
	}
	if date, err := time.Parse("2006:01:02 15:04:05", textValue(record["DateTimeOriginal"])); err == nil {
		obs.CaptureMonth = date.Format("2006-01")
	}
	return obs, nil
}

// textValue returns a trimmed recorded string or an empty unknown value.
func textValue(raw json.RawMessage) string {
	var value string
	if json.Unmarshal(metadataValue(raw), &value) != nil {
		return ""
	}
	return strings.TrimSpace(value)
}

// positiveNumber accepts only finite, positive recorded numeric values.
func positiveNumber(raw json.RawMessage) *float64 {
	raw = metadataValue(raw)
	var value float64
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) || json.Unmarshal(raw, &value) != nil ||
		value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return nil
	}
	return &value
}

// metadataValue unwraps ExifTool's long-format values while accepting plain values.
func metadataValue(raw json.RawMessage) json.RawMessage {
	var structured struct {
		Value json.RawMessage `json:"val"`
	}
	if json.Unmarshal(raw, &structured) == nil && len(structured.Value) > 0 {
		return structured.Value
	}
	return raw
}

// positiveRationalNumber preserves the original EXIF fraction when available.
func positiveRationalNumber(raw json.RawMessage) *float64 {
	var structured struct {
		Rational string `json:"rat"`
	}
	if json.Unmarshal(raw, &structured) == nil && structured.Rational != "" {
		rational, ok := new(big.Rat).SetString(structured.Rational)
		if !ok || rational.Sign() <= 0 {
			return nil
		}
		value, _ := rational.Float64()
		if value <= 0 || math.IsInf(value, 0) {
			return nil
		}
		return &value
	}
	return positiveNumber(raw)
}
