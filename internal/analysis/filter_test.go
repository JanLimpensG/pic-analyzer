package analysis

import (
	"math"
	"reflect"
	"testing"

	"pic-analyzer/internal/metadata"
)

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
