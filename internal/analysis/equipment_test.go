package analysis

import (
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
