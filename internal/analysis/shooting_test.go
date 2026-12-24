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

func TestISORanges(t *testing.T) {
	tests := []struct {
		value float64
		label string
	}{
		{50, "Up to 100"},
		{100, "Up to 100"},
		{math.Nextafter(100, math.Inf(1)), "101 to 200"},
		{200, "101 to 200"},
		{400, "201 to 400"},
		{800, "401 to 800"},
		{1600, "801 to 1600"},
		{3200, "1601 to 3200"},
		{6400, "3201 to 6400"},
		{12800, "6401 to 12800"},
		{12801, "12801 and above"},
	}
	for _, tt := range tests {
		t.Run(tt.label+"/"+number(&tt.value, "", ""), func(t *testing.T) {
			got := Shooting([]metadata.Observation{{ISO: &tt.value}})[0]
			if got.Denominator != 1 || got.UnknownCount != 0 || len(got.Categories) != 1 ||
				got.Categories[0].Label != tt.label || got.Categories[0].Percentage != 100 {
				t.Fatalf("unexpected ISO range: %+v", got)
			}
		})
	}
}

func TestISORangeCountsAndUnknowns(t *testing.T) {
	low, middle, high := 100.0, 250.0, 400.0
	zero, negative, nan, infinite := 0.0, -1.0, math.NaN(), math.Inf(1)
	observations := []metadata.Observation{
		{ISO: &high}, {ISO: &low}, {ISO: &middle}, {},
		{ISO: &zero}, {ISO: &negative}, {ISO: &nan}, {ISO: &infinite},
	}
	got := Shooting(observations)[0]
	if got.Denominator != 8 || got.UnknownCount != 5 || len(got.Categories) != 2 ||
		got.Categories[0].Label != "Up to 100" || got.Categories[0].Count != 1 || got.Categories[0].Percentage != 12.5 ||
		got.Categories[1].Label != "201 to 400" || got.Categories[1].Count != 2 || got.Categories[1].Percentage != 25 {
		t.Fatalf("unexpected ISO counts: %+v", got)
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
