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

// TestRealMixedBrandSamples reads the authorized sample collection without changing it.
func TestRealMixedBrandSamples(t *testing.T) {
	root := os.Getenv("PIC_ANALYZER_TEST_FOLDER")
	if root == "" {
		t.Skip("set PIC_ANALYZER_TEST_FOLDER to run the local photo check")
	}
	type fingerprint struct {
		hash [32]byte
		time int64
	}
	snapshot := func() (map[string]fingerprint, error) {
		files := make(map[string]fingerprint)
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
				return nil
			}
			hash, timestamp, err := fileFingerprint(path)
			if err != nil {
				return err
			}
			files[path] = fingerprint{hash, timestamp}
			return nil
		})
		return files, err
	}
	before, err := snapshot()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		after, err := snapshot()
		if err != nil {
			t.Errorf("could not fingerprint the sample collection after analysis: %v", err)
		} else if !reflect.DeepEqual(before, after) {
			t.Error("sample paths, contents, or modification times changed")
		}
	})
	reader, err := metadata.NewReader()
	if err != nil {
		t.Fatal(err)
	}
	observations, issues, err := Scan(context.Background(), root, reader)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		t.Fatalf("sample scan reported %d issues", len(issues))
	}
	counts := make(map[string]int)
	expectedBrands := make(map[string]int)
	expectedUnknown := 0
	var requests []metadata.Request
	for _, observation := range observations {
		counts[observation.Format]++
		expected := ""
		if observation.Manufacturer != "" {
			expected = rawCameraManufacturer(observation.Format)
			if expected == "" {
				expected = normalizeCameraManufacturer(observation.Manufacturer)
			}
		}
		if expected == "" {
			expectedUnknown++
		} else {
			expectedBrands[expected]++
		}
		if counts[observation.Format] <= 2 {
			requests = append(requests, metadata.Request{Path: observation.Path, Format: observation.Format})
		}
	}
	for _, format := range []string{"RAF", "JPEG", "ORF", "RW2"} {
		if counts[format] == 0 {
			t.Errorf("no %s samples were inspected", format)
		}
	}
	brands := CameraBrands(observations)
	actualBrands := make(map[string]int)
	for _, category := range brands.Categories {
		actualBrands[category.Label] = category.Count
	}
	if brands.UnknownCount != expectedUnknown || !reflect.DeepEqual(actualBrands, expectedBrands) {
		t.Errorf("unexpected camera-brand totals: %v, unknown %d", actualBrands, brands.UnknownCount)
	}
	distributions := append(Equipment(observations), Shooting(observations)...)
	distributions = append(distributions, brands)
	for _, distribution := range distributions {
		total := distribution.UnknownCount
		for _, category := range distribution.Categories {
			total += category.Count
		}
		if distribution.Denominator != len(observations) || total != len(observations) {
			t.Errorf("%s did not count each image once", distribution.Kind)
		}
	}
	collection := NewCollection(observations)
	for _, brand := range brands.Categories {
		view, err := collection.Filter("samples", "cameraBrand", brand.ID)
		if err != nil || view.MatchingCount != expectedBrands[brand.Label] {
			t.Fatalf("brand filter %s: count %d, error %v", brand.Label, view.MatchingCount, err)
		}
		for _, distribution := range view.Distributions {
			if distribution.Kind != "cameraBrand" && distribution.Denominator != view.MatchingCount {
				t.Errorf("%s subset denominator is %d, want %d", distribution.Kind, distribution.Denominator, view.MatchingCount)
			}
		}
	}
	batch, err := reader.ReadBatch(context.Background(), requests)
	if err != nil {
		t.Fatal(err)
	}
	for i, request := range requests {
		single, err := reader.Read(context.Background(), request.Path, request.Format)
		if err != nil || batch[i].Err != nil || !reflect.DeepEqual(single, batch[i].Observation) {
			t.Errorf("%s batch and individual results differ: single error %v, batch error %v", request.Format, err, batch[i].Err)
		}
	}
	t.Logf("inspected sample counts by format: %v", counts)
}
