package analysis

import (
	"math"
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
		{15, "<= 15 mm"},
		{15.5, "> 15 to <= 20 mm"},
		{20, "> 15 to <= 20 mm"},
		{math.Nextafter(20, math.Inf(1)), "> 20 to <= 24 mm"},
		{24, "> 20 to <= 24 mm"},
		{35, "> 24 to <= 35 mm"},
		{50, "> 35 to <= 50 mm"},
		{70, "> 50 to <= 70 mm"},
		{100, "> 70 to <= 100 mm"},
		{200, "> 100 to <= 200 mm"},
		{400, "> 200 to <= 400 mm"},
		{math.Nextafter(400, math.Inf(1)), "> 400 mm"},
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
		got.Categories[0].Label != "<= 15 mm" || got.Categories[0].Count != 1 || got.Categories[0].Percentage != 20 ||
		got.Categories[1].Label != "> 15 to <= 20 mm" || got.Categories[1].Count != 3 || got.Categories[1].Percentage != 60 {
		t.Fatalf("unexpected focal-length counts: %+v", got)
	}
}
