package analysis

import (
	"testing"

	"pic-analyzer/internal/metadata"
)

func TestShootingDistributions(t *testing.T) {
	iso, shutter := 400.0, 0.008
	observations := []metadata.Observation{
		{Format: "RAF", ISO: &iso, ShutterSpeed: &shutter, CaptureMonth: "2024-07"},
		{Format: "JPEG"},
	}
	distributions := Shooting(observations)
	if len(distributions) != 4 {
		t.Fatalf("got %d distributions", len(distributions))
	}
	for _, distribution := range distributions[:3] {
		if distribution.UnknownCount != 1 || distribution.Denominator != 2 || len(distribution.Categories) != 1 ||
			distribution.Categories[0].Percentage != 50 {
			t.Fatalf("unexpected %s distribution: %+v", distribution.Kind, distribution)
		}
	}
	format := distributions[3]
	if format.UnknownCount != 0 || len(format.Categories) != 2 || format.Categories[0].Percentage != 50 {
		t.Fatalf("unexpected format distribution: %+v", format)
	}
}
