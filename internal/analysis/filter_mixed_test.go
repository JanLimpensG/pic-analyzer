package analysis

import (
	"math"
	"testing"

	"pic-analyzer/internal/metadata"
)

func TestFilterPercentagesAndReplacementUseFullCollection(t *testing.T) {
	low, high := 100.0, 800.0
	observations := []metadata.Observation{
		{ISO: &low, Manufacturer: "Sony", Camera: "A"},
		{ISO: &low, Manufacturer: "Nikon", Camera: "B"},
		{ISO: &low},
		{ISO: &high, Manufacturer: "Sony", Camera: "A"},
	}

	collection := NewCollection(observations)
	iso, err := collection.Filter("r", "iso", collection.assignments["iso"][0])
	if err != nil {
		t.Fatal(err)
	}
	camera := iso.Distributions[3]
	if iso.MatchingCount != 3 || camera.UnknownCount != 1 || len(camera.Categories) != 2 {
		t.Fatalf("unexpected camera subset: %+v", camera)
	}
	for _, category := range camera.Categories {
		if category.Count != 1 || math.Abs(category.Percentage-100.0/3) > 1e-10 {
			t.Fatalf("unexpected category share: %+v", category)
		}
	}
	cameraView, err := collection.Filter("r", "camera", collection.assignments["camera"][0])
	if err != nil || cameraView.MatchingCount != 2 {
		t.Fatalf("replacement did not use full collection: %+v, %v", cameraView, err)
	}
}

func TestRatingChartIntersectionPreservesBaselineAndUnknown(t *testing.T) {
	stars := 3
	low, high := 100.0, 800.0
	collection := NewCollection([]metadata.Observation{
		{ISO: &low, Camera: "A", Rating: metadata.Rating{State: metadata.RatingRated, Stars: stars}},
		{ISO: &low, Rating: metadata.Rating{State: metadata.RatingRated, Stars: stars}},
		{ISO: &high, Camera: "B", Rating: metadata.Rating{State: metadata.RatingRated, Stars: stars}},
		{ISO: &low, Camera: "B"},
	})
	chart := &ChartSelection{Kind: "iso", CategoryID: collection.assignments["iso"][0]}
	view, err := collection.View("r", RatingSelection{Mode: "rated", Stars: &stars}, chart)
	if err != nil || view.RatingCount != 3 || view.MatchingCount != 2 {
		t.Fatalf("unexpected intersection: %+v, %v", view, err)
	}
	for _, dist := range view.Distributions {
		if dist.Kind == "iso" && dist.Denominator != 3 {
			t.Errorf("source denominator: %+v", dist)
		}
		if dist.Kind == "camera" && (dist.Denominator != 2 || dist.UnknownCount != 1 ||
			len(dist.Categories) != 1 || dist.Categories[0].Percentage != 50) {
			t.Errorf("camera subset: %+v", dist)
		}
	}
}
