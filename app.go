package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"pic-analyzer/internal/analysis"
	"pic-analyzer/internal/metadata"
)

// App exposes the local folder selection and analysis operations to the UI.
type App struct {
	ctx        context.Context
	mu         sync.RWMutex
	collection *analysis.Collection
	revision   uint64
}

// NewApp creates an application instance.
func NewApp() *App {
	return &App{}
}

// startup stores the Wails context used by the native folder picker.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// SelectFolder opens a native picker and returns an empty path when cancelled.
func (a *App) SelectFolder() (string, error) {
	folder, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Choose a photo folder",
	})
	if err != nil {
		return "", fmt.Errorf("select folder: %w", err)
	}
	return folder, nil
}

// AnalyzeFolder inspects a folder without modifying its files or other user data.
func (a *App) AnalyzeFolder(folder string) (analysis.Result, error) {
	absolute, err := filepath.Abs(folder)
	if err != nil {
		return analysis.Result{}, fmt.Errorf("resolve folder: %w", err)
	}
	reader, err := metadata.NewReader()
	if err != nil {
		return analysis.Result{}, err
	}
	observations, issues, err := analysis.ScanWithProgress(a.ctx, absolute, reader, func(progress analysis.ScanProgress) {
		runtime.EventsEmit(a.ctx, "analysis:progress", progress)
	})
	if err != nil {
		return analysis.Result{}, err
	}
	collection := analysis.NewCollection(observations)
	view, err := collection.View("", analysis.RatingSelection{Mode: "unrated"}, nil)
	if err != nil {
		return analysis.Result{}, fmt.Errorf("prepare initial view: %w", err)
	}
	revision := a.publishPrepared(collection)
	view.Revision = revision
	return analysis.Result{
		Revision:       revision,
		SelectedFolder: absolute,
		Status:         "completed",
		InspectedCount: len(observations),
		Issues:         issues,
		Distributions:  view.Distributions,
		View:           view,
	}, nil
}

// publishCollection replaces the retained collection after successful analysis.
func (a *App) publishCollection(observations []metadata.Observation) (*analysis.Collection, string) {
	collection := analysis.NewCollection(observations)
	return collection, a.publishPrepared(collection)
}

// publishPrepared atomically replaces the retained collection after its initial view succeeds.
func (a *App) publishPrepared(collection *analysis.Collection) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.revision++
	a.collection = collection
	return strconv.FormatUint(a.revision, 10)
}

// ApplyRatingFilter calculates a revision-checked view without rereading images.
func (a *App) ApplyRatingFilter(revision string, rating analysis.RatingSelection, chart *analysis.ChartSelection) (analysis.RatingView, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.collection == nil || revision == "" || revision != strconv.FormatUint(a.revision, 10) {
		return analysis.RatingView{}, fmt.Errorf("analysis has changed; select a filter from the current collection")
	}
	return a.collection.View(revision, rating, chart)
}

// ApplyFilter calculates a view for a category in the current analyzed collection.
func (a *App) ApplyFilter(revision, kind, categoryID string) (analysis.FilteredView, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.collection == nil || revision == "" || revision != strconv.FormatUint(a.revision, 10) {
		return analysis.FilteredView{}, fmt.Errorf("analysis has changed; select a category from the current collection")
	}
	return a.collection.Filter(revision, kind, categoryID)
}
