package main

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"pic-analyzer/internal/analysis"
	"pic-analyzer/internal/metadata"
)

func TestRatingFilterRevisionAndSnapshot(t *testing.T) {
	stars := 4
	app := NewApp()
	collection, revision := app.publishCollection([]metadata.Observation{
		{Rating: metadata.Rating{State: metadata.RatingRated, Stars: stars}, Format: "RAF"},
		{Format: "JPEG"},
		{Rating: metadata.Rating{State: metadata.RatingInvalid}, Format: "JPEG"},
	})
	rating := analysis.RatingSelection{Mode: "rated", Stars: &stars}
	view, err := app.ApplyRatingFilter(revision, rating, nil)
	if err != nil || view.Revision != revision || view.MatchingCount != 1 || view.InvalidRatingCount != 1 {
		t.Fatalf("unexpected snapshot: %+v, %v", view, err)
	}
	if _, err := app.ApplyRatingFilter("stale", rating, nil); err == nil {
		t.Fatal("expected stale revision error")
	}
	if _, err := app.ApplyRatingFilter(revision, analysis.RatingSelection{Mode: "rated"}, nil); err == nil {
		t.Fatal("expected invalid rating error")
	}
	again, err := app.ApplyRatingFilter(revision, rating, nil)
	if err != nil || !reflect.DeepEqual(view, again) || app.collection != collection {
		t.Fatalf("failure replaced collection or view: %+v, %v", again, err)
	}
}

func TestRatingFilterFailureAndCollectionReplacement(t *testing.T) {
	app := NewApp()
	first, revision := app.publishCollection([]metadata.Observation{
		{Format: "RAF"},
		{Format: "JPEG", Rating: metadata.Rating{State: metadata.RatingInvalid}},
	})
	format := first.Distributions()[7]
	chart := &analysis.ChartSelection{Kind: "format", CategoryID: format.Categories[0].ID}
	before, err := app.ApplyRatingFilter(revision, analysis.RatingSelection{Mode: "any"}, chart)
	if err != nil || before.InvalidRatingCount != 1 {
		t.Fatalf("initial view: %+v, %v", before, err)
	}
	if _, err := app.ApplyRatingFilter(revision, analysis.RatingSelection{Mode: "wrong"}, chart); err == nil {
		t.Fatal("expected invalid filter error")
	}
	after, err := app.ApplyRatingFilter(revision, analysis.RatingSelection{Mode: "any"}, chart)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("failed filter changed view: %+v, %v", after, err)
	}
	_, next := app.publishCollection(nil)
	if next == revision {
		t.Fatal("replacement reused revision")
	}
	if _, err := app.ApplyRatingFilter(revision, analysis.RatingSelection{Mode: "any"}, chart); err == nil {
		t.Fatal("expected stale revision error")
	}
}

func TestFilterSubsetAndErrors(t *testing.T) {
	low, high := 100.0, 800.0
	app := NewApp()
	collection, revision := app.publishCollection([]metadata.Observation{
		{ISO: &low, Manufacturer: "Sony", Camera: "A", Format: "ARW"},
		{ISO: &low, Manufacturer: "Nikon", Camera: "B", Format: "NEF"},
		{ISO: &high, Manufacturer: "Sony", Camera: "A", Format: "ARW"},
		{Manufacturer: "Sony", Format: "JPEG"},
	})
	all := collection.Distributions()
	iso := all[4]
	got, err := app.ApplyFilter(revision, "iso", iso.Categories[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.MatchingCount != 2 || got.TotalCount != 4 || len(got.Distributions) != 9 ||
		!reflect.DeepEqual(got.Distributions[4], iso) || got.Distributions[3].Denominator != 2 {
		t.Fatalf("unexpected filtered view: %+v", got)
	}
	unknown, err := app.ApplyFilter(revision, "iso", iso.UnknownID)
	if err != nil || unknown.MatchingCount != 1 {
		t.Fatalf("unknown ISO filter: %+v, %v", unknown, err)
	}
	for _, invalid := range [][3]string{
		{"stale", "iso", iso.Categories[0].ID},
		{revision, "wrong", iso.Categories[0].ID},
		{revision, "iso", "missing"},
		{revision, "format", all[7].UnknownID},
	} {
		if _, err := app.ApplyFilter(invalid[0], invalid[1], invalid[2]); err == nil {
			t.Errorf("expected error for %v", invalid)
		}
	}
	again, err := app.ApplyFilter(revision, "iso", iso.Categories[0].ID)
	if err != nil || !reflect.DeepEqual(got, again) {
		t.Fatalf("invalid request changed the collection: %+v, %v", again, err)
	}
}

type countingReader struct{ calls int }

func (r *countingReader) Read(_ context.Context, path, format string) (metadata.Observation, error) {
	r.calls++
	return metadata.Observation{Path: path, Format: format}, nil
}

func TestCollectionReplacementAndFilterDoNotReadPhotos(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "photo.raf"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	reader := &countingReader{}
	observations, _, err := analysis.Scan(context.Background(), root, reader)
	if err != nil || reader.calls != 1 {
		t.Fatalf("scan: %d reads, %v", reader.calls, err)
	}
	app := NewApp()
	first, revision := app.publishCollection(observations)
	format := first.Distributions()[7]
	for i := 0; i < 2; i++ {
		if _, err := app.ApplyFilter(revision, "format", format.Categories[0].ID); err != nil {
			t.Fatal(err)
		}
		if _, err := app.ApplyRatingFilter(revision, analysis.RatingSelection{Mode: "unrated"}, nil); err != nil {
			t.Fatal(err)
		}
	}
	if reader.calls != 1 {
		t.Fatalf("filtering reread photos: %d reads", reader.calls)
	}
	t.Setenv("PATH", t.TempDir())
	app.ctx = context.Background()
	if _, err := app.AnalyzeFolder(root); err == nil {
		t.Fatal("expected unavailable ExifTool to fail")
	}
	if _, err := app.ApplyFilter(revision, "format", format.Categories[0].ID); err != nil {
		t.Fatalf("failed analysis replaced the collection: %v", err)
	}
	_, nextRevision := app.publishCollection(nil)
	if revision == nextRevision {
		t.Fatal("successful new collection reused its revision")
	}
	if _, err := app.ApplyFilter(revision, "format", format.Categories[0].ID); err == nil {
		t.Fatal("expected stale collection error")
	}
}
