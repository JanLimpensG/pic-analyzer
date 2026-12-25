package analysis

import (
	"math"
	"reflect"
	"testing"

	"pic-analyzer/internal/metadata"
)

func TestRatingAndChartViews(t *testing.T) {
	iso100, iso400 := 100.0, 400.0
	four := 4
	collection := NewCollection([]metadata.Observation{
		{ISO: &iso100, Rating: metadata.Rating{State: metadata.RatingRated, Stars: 4}},
		{ISO: &iso400, Rating: metadata.Rating{State: metadata.RatingRated, Stars: 4}},
		{ISO: &iso100},
		{Rating: metadata.Rating{State: metadata.RatingInvalid}},
	})
	chart := &ChartSelection{Kind: "iso", CategoryID: collection.assignments["iso"][0]}
	view, err := collection.View("1", RatingSelection{Mode: "rated", Stars: &four}, chart)
	if err != nil || view.RatingCount != 2 || view.MatchingCount != 1 || view.InvalidRatingCount != 1 {
		t.Fatalf("unexpected intersection: %+v, %v", view, err)
	}
	for _, dist := range view.Distributions {
		want := 1
		if dist.Kind == "iso" {
			want = 2
		}
		if dist.Denominator != want {
			t.Errorf("%s denominator = %d, want %d", dist.Kind, dist.Denominator, want)
		}
	}
	emptyChart := &ChartSelection{Kind: "iso", CategoryID: collection.assignments["iso"][3]}
	empty, err := collection.View("1", RatingSelection{Mode: "rated", Stars: &four}, emptyChart)
	if err != nil || empty.MatchingCount != 0 || empty.RatingCount != 2 || empty.Chart == nil {
		t.Fatalf("previously valid zero intersection: %+v, %v", empty, err)
	}
	for _, dist := range empty.Distributions {
		if dist.Kind != "iso" && (dist.Denominator != 0 || len(dist.Categories) != 0 || dist.UnknownCount != 0) {
			t.Errorf("non-empty zero distribution: %+v", dist)
		}
	}
	any, err := collection.View("1", RatingSelection{Mode: "any"}, nil)
	if err != nil || any.MatchingCount != 4 {
		t.Fatalf("any rating: %+v, %v", any, err)
	}
	unrated, err := collection.View("1", RatingSelection{Mode: "unrated"}, nil)
	if err != nil || unrated.MatchingCount != 1 {
		t.Fatalf("unrated: %+v, %v", unrated, err)
	}
	for _, selection := range []RatingSelection{
		{Mode: "rated"}, {Mode: "any", Stars: &four}, {Mode: "invalid"},
	} {
		if _, err := collection.View("1", selection, nil); err == nil {
			t.Errorf("accepted invalid selection %+v", selection)
		}
	}
	if _, err := collection.View("1", RatingSelection{Mode: "any"}, &ChartSelection{Kind: "iso", CategoryID: "invalid"}); err == nil {
		t.Fatal("accepted invalid chart category")
	}
}

func TestAnyAndUnratedKeepInvalidSeparate(t *testing.T) {
	stars := 2
	collection := NewCollection([]metadata.Observation{
		{},
		{Rating: metadata.Rating{State: metadata.RatingInvalid}},
		{Rating: metadata.Rating{State: metadata.RatingRated, Stars: stars}},
	})
	for _, tt := range []struct {
		selection RatingSelection
		want      int
	}{
		{RatingSelection{Mode: "any"}, 3},
		{RatingSelection{Mode: "unrated"}, 1},
		{RatingSelection{Mode: "rated", Stars: &stars}, 1},
	} {
		view, err := collection.View("1", tt.selection, nil)
		if err != nil || view.MatchingCount != tt.want || view.InvalidRatingCount != 1 {
			t.Errorf("%+v: view=%+v err=%v", tt.selection, view, err)
		}
	}
	absent := 5
	empty, err := collection.View("1", RatingSelection{Mode: "rated", Stars: &absent}, nil)
	if err != nil || empty.MatchingCount != 0 || empty.Distributions[0].Denominator != 0 {
		t.Fatalf("empty rating: %+v, %v", empty, err)
	}
}

func TestCollectionPreservesDistributionsAndCategoryIdentity(t *testing.T) {
	first, second := 100.0, 400.0
	observations := []metadata.Observation{
		{ISO: &first, LensManufacturer: "Sony", Lens: "35mm", Format: "RAF"},
		{ISO: &second, Lens: "Sony 35mm", Format: "JPEG"},
		{Lens: "Unknown", Format: "JPEG"},
		{Format: "RAF"},
	}
	collection := NewCollection(observations)
	got := collection.Distributions()
	want := append(Equipment(observations), Shooting(observations)...)
	want = append(want, CameraBrands(observations))
	if len(got) != 9 || !reflect.DeepEqual(got, want) {
		t.Fatalf("full distributions differ: got %+v, want %+v", got, want)
	}
	lens := got[2]
	if len(lens.Categories) != 3 || lens.UnknownCount != 1 {
		t.Fatalf("unexpected lens categories: %+v", lens)
	}
	ids := make(map[string]bool)
	recordedUnknown := false
	for _, category := range lens.Categories {
		if category.ID == "" || ids[category.ID] || category.ID == lens.UnknownID {
			t.Fatalf("category identity collision: %+v", lens)
		}
		ids[category.ID] = true
		recordedUnknown = recordedUnknown || category.Label == "Unknown (recorded value)"
	}
	if !recordedUnknown {
		t.Fatal("recorded Unknown label was not distinguished from missing metadata")
	}
	if collection.assignments["lens"][2] == collection.assignments["lens"][3] {
		t.Fatal("known label Unknown was merged with unknown metadata")
	}
}

func TestCollectionRangeAssignmentsRespectExactBoundaries(t *testing.T) {
	iso1, iso2 := 100.0, math.Nextafter(100, math.Inf(1))
	focal1, focal2 := 15.0, math.Nextafter(15, math.Inf(1))
	shutter1, shutter2 := 1.0/1000, math.Nextafter(1.0/1000, math.Inf(1))
	collection := NewCollection([]metadata.Observation{
		{ISO: &iso1, FocalLength: &focal1, ShutterSpeed: &shutter1},
		{ISO: &iso2, FocalLength: &focal2, ShutterSpeed: &shutter2},
	})
	for _, kind := range []string{"iso", "focalLength", "shutterSpeed"} {
		ids := collection.assignments[kind]
		if len(ids) != 2 || ids[0] == ids[1] {
			t.Errorf("%s boundary assignments: %v", kind, ids)
		}
	}
}

func TestFilterAllChartsAndStableEquipmentLabels(t *testing.T) {
	iso, focal, shutter, aperture := 100.0, 35.0, 1.0/250, 2.8
	observations := []metadata.Observation{
		{ISO: &iso, FocalLength: &focal, ShutterSpeed: &shutter, Aperture: &aperture, Manufacturer: "Sony", Camera: "X", LensManufacturer: "Sony", Lens: "35mm", Format: "ARW", CaptureMonth: "2024-01"},
		{ISO: &iso, FocalLength: &focal, ShutterSpeed: &shutter, Aperture: &aperture, Manufacturer: "Sony", Camera: "X", LensManufacturer: "Sony", Lens: "35mm", Format: "ARW", CaptureMonth: "2024-01"},
		{Manufacturer: "Nikon", Camera: "Y", Lens: "Sony 35mm", Format: "JPEG", CaptureMonth: "2024-02"},
		{Format: "JPEG"},
	}

	collection := NewCollection(observations)
	for _, source := range collection.Distributions() {
		t.Run(source.Kind, func(t *testing.T) {
			view, err := collection.Filter("revision", source.Kind, collection.assignments[source.Kind][0])
			if err != nil || view.MatchingCount != 2 || view.TotalCount != 4 {
				t.Fatalf("unexpected view: %+v, %v", view, err)
			}
			for _, distribution := range view.Distributions {
				if distribution.Kind == source.Kind {
					if !reflect.DeepEqual(distribution, source) {
						t.Errorf("source chart changed: %+v", distribution)
					}
					continue
				}
				if distribution.Denominator != 2 || distribution.UnknownCount != 0 ||
					len(distribution.Categories) != 1 || distribution.Categories[0].Count != 2 ||
					distribution.Categories[0].Percentage != 100 {
					t.Errorf("unexpected %s subset: %+v", distribution.Kind, distribution)
				}
				if distribution.Kind == "lens" && len(distribution.Categories) == 1 && distribution.Categories[0].Label != "Sony 35mm (Sony)" {
					t.Errorf("equipment label changed across subset: %+v", distribution)
				}
			}
		})
	}
}
