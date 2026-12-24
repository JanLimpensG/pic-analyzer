package analysis

import (
	"math"
	"reflect"
	"testing"

	"pic-analyzer/internal/metadata"
)

func TestEquipmentDistributionsCountImagesAndUnknowns(t *testing.T) {
	aperture := 2.8
	focal := 35.0
	observations := []metadata.Observation{
		{Format: "RAF", Aperture: &aperture, FocalLength: &focal, Camera: "X-T5", Lens: "XF 35mm"},
		{Format: "JPEG", Aperture: &aperture, FocalLength: &focal, Camera: "X-T5", Lens: "XF 35mm"},
		{Format: "JPEG"},
	}
	distributions := Equipment(observations)
	if len(distributions) != 4 {
		t.Fatalf("got %d distributions", len(distributions))
	}
	for _, distribution := range distributions {
		if distribution.Denominator != 3 || distribution.UnknownCount != 1 || len(distribution.Categories) != 1 {
			t.Fatalf("unexpected %s distribution: %+v", distribution.Kind, distribution)
		}
		category := distribution.Categories[0]
		if category.Count != 2 || category.Percentage < 66.66 || category.Percentage > 66.67 {
			t.Fatalf("unexpected %s category: %+v", distribution.Kind, category)
		}
	}
}

func TestCameraAndLensManufacturers(t *testing.T) {
	observations := []metadata.Observation{
		{Manufacturer: "Sony", Camera: "Sony X", LensManufacturer: "Sigma", Lens: "Sigma 35mm"},
		{Manufacturer: "Sony", Camera: "X", LensManufacturer: "Sigma", Lens: "35mm"},
		{Manufacturer: "Nikon", Camera: "X", LensManufacturer: "Sony", Lens: "35mm"},
		{Manufacturer: "Panasonic", Camera: "Y", Lens: "35mm"},
		{Manufacturer: "Olympus"},
		{},
	}
	equipment := Equipment(observations)
	check := func(distribution Distribution, expected map[string]int, unknown int) {
		t.Helper()
		if distribution.Denominator != len(observations) || distribution.UnknownCount != unknown {
			t.Errorf("%s: wrong denominator or unknown: %+v", distribution.Kind, distribution)
		}
		got := make(map[string]int)
		for _, category := range distribution.Categories {
			got[category.Label] += category.Count
		}
		if !reflect.DeepEqual(got, expected) {
			t.Errorf("%s: counts = %v, want %v", distribution.Kind, got, expected)
		}
	}
	check(equipment[2], map[string]int{"Sigma 35mm": 2, "Sony 35mm": 1, "35mm": 1}, 2)
	check(equipment[3], map[string]int{"Sony X": 2, "Nikon X": 1, "Panasonic Y": 1}, 2)
	check(CameraBrands(observations), map[string]int{"Sony": 2, "Nikon": 1, "Panasonic": 1, "Olympus": 1}, 1)
}

func TestEquipmentLabelsKeepDistinctIdentities(t *testing.T) {
	observations := []metadata.Observation{
		{LensManufacturer: "Sigma", Lens: "Art Sigma 35mm"},
		{LensManufacturer: "Sony", Lens: "35mm"},
		{Lens: "Sony 35mm"},
	}
	lenses := Equipment(observations)[2]
	labels := make(map[string]bool)
	for _, category := range lenses.Categories {
		labels[category.Label] = true
	}
	if len(labels) != 3 || !labels["Art Sigma 35mm"] ||
		!labels["Sony 35mm (Sony)"] || !labels["Sony 35mm (manufacturer unknown)"] {
		t.Fatalf("equipment identities or labels were lost: %+v", lenses)
	}
}

func TestEmptyEquipmentDistributions(t *testing.T) {
	for _, distribution := range Equipment(nil) {
		if distribution.Denominator != 0 || len(distribution.Categories) != 0 {
			t.Fatalf("unexpected empty distribution: %+v", distribution)
		}
	}
}

func TestFocalLengthRanges(t *testing.T) {
	tests := []struct {
		value float64
		label string
	}{
		{15, "Up to 15 mm"},
		{15.5, "16 to 20 mm"},
		{20, "16 to 20 mm"},
		{math.Nextafter(20, math.Inf(1)), "21 to 24 mm"},
		{24, "21 to 24 mm"},
		{35, "25 to 35 mm"},
		{50, "36 to 50 mm"},
		{70, "51 to 70 mm"},
		{100, "71 to 100 mm"},
		{200, "101 to 200 mm"},
		{400, "201 to 400 mm"},
		{math.Nextafter(400, math.Inf(1)), "401 mm and above"},
	}
	for _, tt := range tests {
		t.Run(tt.label+"/"+number(&tt.value, "", ""), func(t *testing.T) {
			got := Equipment([]metadata.Observation{{FocalLength: &tt.value}})[1]
			if got.Denominator != 1 || got.UnknownCount != 0 || len(got.Categories) != 1 ||
				got.Categories[0].Label != tt.label || got.Categories[0].Percentage != 100 {
				t.Fatalf("unexpected focal-length range: %+v", got)
			}
		})
	}
}

func TestInvalidFocalLengthsAreUnknown(t *testing.T) {
	zero, negative, nan, infinite := 0.0, -1.0, math.NaN(), math.Inf(1)
	observations := []metadata.Observation{
		{}, {FocalLength: &zero}, {FocalLength: &negative}, {FocalLength: &nan}, {FocalLength: &infinite},
	}
	got := Equipment(observations)[1]
	if got.Denominator != len(observations) || got.UnknownCount != len(observations) || len(got.Categories) != 0 {
		t.Fatalf("invalid focal lengths should be unknown: %+v", got)
	}
}

func TestFocalLengthRangeCounts(t *testing.T) {
	first, fractional, next, boundary := 15.0, 15.5, 16.0, 20.0
	observations := []metadata.Observation{
		{FocalLength: &first}, {FocalLength: &fractional}, {FocalLength: &next}, {FocalLength: &boundary}, {},
	}
	got := Equipment(observations)[1]
	if got.Denominator != 5 || got.UnknownCount != 1 || len(got.Categories) != 2 ||
		got.Categories[0].Label != "Up to 15 mm" || got.Categories[0].Count != 1 || got.Categories[0].Percentage != 20 ||
		got.Categories[1].Label != "16 to 20 mm" || got.Categories[1].Count != 3 || got.Categories[1].Percentage != 60 {
		t.Fatalf("unexpected focal-length counts: %+v", got)
	}
}
