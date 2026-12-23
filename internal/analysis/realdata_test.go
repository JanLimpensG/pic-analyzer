package analysis

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"pic-analyzer/internal/metadata"
)

// TestRealFujifilmSamples is an opt-in check against local, unmodified photographs.
func TestRealFujifilmSamples(t *testing.T) {
	root := os.Getenv("PIC_ANALYZER_TEST_FOLDER")
	if root == "" {
		t.Skip("set PIC_ANALYZER_TEST_FOLDER to run the local photo check")
	}
	reader, err := metadata.NewReader()
	if err != nil {
		t.Fatal(err)
	}
	var observations []metadata.Observation
	var fingerprints [][32]byte
	var timestamps []int64
	counts := map[string]int{"RAF": 0, "JPEG": 0}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		format := imageFormat(filepath.Ext(path))
		if (format != "RAF" && format != "JPEG") || counts[format] >= 2 {
			return nil
		}
		before, timestamp, err := fileFingerprint(path)
		if err != nil {
			return err
		}
		obs, err := reader.Read(context.Background(), path, format)
		if err != nil {
			return err
		}
		after, afterTimestamp, err := fileFingerprint(path)
		if err != nil {
			return err
		}
		if before != after || timestamp != afterTimestamp {
			return errors.New("image contents or modification time changed")
		}
		if format == "JPEG" && !strings.EqualFold(obs.Manufacturer, "FUJIFILM") {
			return nil
		}
		if obs.Aperture == nil || obs.FocalLength == nil || obs.Camera == "" || obs.Lens == "" {
			return fmt.Errorf("%s sample is missing equipment metadata", format)
		}
		observations = append(observations, obs)
		fingerprints = append(fingerprints, before)
		timestamps = append(timestamps, timestamp)
		counts[format]++
		if counts["RAF"] == 2 && counts["JPEG"] == 2 {
			return fs.SkipAll
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(observations) != 4 {
		t.Fatalf("need two RAF and two Fujifilm JPEG samples; got RAF=%d, JPEG=%d", counts["RAF"], counts["JPEG"])
	}
	requests := make([]metadata.Request, len(observations))
	for i, observation := range observations {
		requests[i] = metadata.Request{Path: observation.Path, Format: observation.Format}
	}
	results, err := reader.ReadBatch(context.Background(), requests)
	if err != nil {
		t.Fatal(err)
	}
	for i, result := range results {
		if result.Err != nil || !reflect.DeepEqual(result.Observation, observations[i]) {
			t.Fatalf("batch metadata differs from individual read: %v", result.Err)
		}
		hash, timestamp, err := fileFingerprint(requests[i].Path)
		if err != nil || hash != fingerprints[i] || timestamp != timestamps[i] {
			t.Fatalf("image changed or could not be verified after batch read: %v", err)
		}
	}
	var rawPath string
	for _, request := range requests {
		if request.Format == "RAF" {
			rawPath = request.Path
			break
		}
	}
	source, err := os.Open(rawPath)
	if err != nil {
		t.Fatal(err)
	}
	unicodePath := filepath.Join(t.TempDir(), "é-写真.raf")
	copyFile, err := os.Create(unicodePath)
	if err != nil {
		source.Close()
		t.Fatal(err)
	}
	_, copyErr := io.Copy(copyFile, source)
	sourceErr := source.Close()
	closeErr := copyFile.Close()
	if err := errors.Join(copyErr, sourceErr, closeErr); err != nil {
		t.Fatal(err)
	}
	unicodeBefore, unicodeTime, err := fileFingerprint(unicodePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reader.Read(context.Background(), unicodePath, "RAF"); err != nil {
		t.Fatalf("read a Unicode path: %v", err)
	}
	unicodeAfter, unicodeAfterTime, err := fileFingerprint(unicodePath)
	if err != nil || unicodeBefore != unicodeAfter || unicodeTime != unicodeAfterTime {
		t.Fatalf("Unicode-named sample changed or could not be verified: %v", err)
	}
	bad := filepath.Join(t.TempDir(), "unreadable.raf")
	if err := os.WriteFile(bad, []byte("not an image"), 0600); err != nil {
		t.Fatal(err)
	}
	mixed, err := reader.ReadBatch(context.Background(), []metadata.Request{
		requests[0], {Path: bad, Format: "RAF"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var imageErr *metadata.FileError
	if mixed[0].Err != nil || !errors.As(mixed[1].Err, &imageErr) {
		t.Fatalf("mixed batch should preserve the readable image and report the unreadable one: %+v", mixed)
	}
	for _, distribution := range append(Equipment(observations), Shooting(observations)...) {
		total := distribution.UnknownCount
		for _, category := range distribution.Categories {
			total += category.Count
		}
		if total != 4 || distribution.Denominator != 4 {
			t.Errorf("%s did not count each image once", distribution.Kind)
		}
	}
	if os.Getenv("PIC_ANALYZER_FULL_SCAN") == "1" {
		all, issues, err := Scan(context.Background(), root, reader)
		if err != nil {
			t.Fatal(err)
		}
		for _, distribution := range append(Equipment(all), Shooting(all)...) {
			total := distribution.UnknownCount
			for _, category := range distribution.Categories {
				total += category.Count
			}
			if total != len(all) || distribution.Denominator != len(all) {
				t.Fatalf("%s did not count the complete collection", distribution.Kind)
			}
		}
		t.Logf("inspected %d images; reported %d issues", len(all), len(issues))
	}
}

func fileFingerprint(path string) ([32]byte, int64, error) {
	var sum [32]byte
	file, err := os.Open(path)
	if err != nil {
		return sum, 0, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return sum, 0, err
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return sum, 0, err
	}
	copy(sum[:], hash.Sum(nil))
	return sum, info.ModTime().UnixNano(), nil
}
