package analysis

import (
	"math"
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

func TestShutterSpeedRanges(t *testing.T) {
	tests := []struct {
		value float64
		label string
	}{
		{1.0 / 2000, "Up to 1/1000 s"},
		{1.0 / 1000, "Up to 1/1000 s"},
		{math.Nextafter(1.0/1000, math.Inf(1)), "1/999 to 1/500 s"},
		{1.0 / 999.5, "1/999 to 1/500 s"},
		{1.0 / 500, "1/999 to 1/500 s"},
		{1.0 / 250, "1/499 to 1/250 s"},
		{1.0 / 125, "1/249 to 1/125 s"},
		{1.0 / 60, "1/124 to 1/60 s"},
		{1.0 / 30, "1/59 to 1/30 s"},
		{1, "1/29 to 1 s"},
		{math.Nextafter(1, math.Inf(1)), "Longer than 1 s"},
	}
	for _, tt := range tests {
		t.Run(tt.label+"/"+number(&tt.value, "", ""), func(t *testing.T) {
			got := Shooting([]metadata.Observation{{ShutterSpeed: &tt.value}})[1]
			if got.Denominator != 1 || got.UnknownCount != 0 || len(got.Categories) != 1 ||
				got.Categories[0].Label != tt.label || got.Categories[0].Percentage != 100 {
				t.Fatalf("unexpected shutter-speed range: %+v", got)
			}
		})
	}
}

func TestInvalidShutterSpeedsAreUnknown(t *testing.T) {
	zero, negative, nan, infinite := 0.0, -1.0, math.NaN(), math.Inf(1)
	observations := []metadata.Observation{
		{}, {ShutterSpeed: &zero}, {ShutterSpeed: &negative}, {ShutterSpeed: &nan}, {ShutterSpeed: &infinite},
	}
	got := Shooting(observations)[1]
	if got.Denominator != len(observations) || got.UnknownCount != len(observations) || len(got.Categories) != 0 {
		t.Fatalf("invalid shutter speeds should be unknown: %+v", got)
	}
}
