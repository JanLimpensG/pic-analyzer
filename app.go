package main

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"pic-analyzer/internal/analysis"
	"pic-analyzer/internal/metadata"
)

// App exposes the local folder selection and analysis operations to the UI.
type App struct {
	ctx context.Context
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
	distributions := append(analysis.Equipment(observations), analysis.Shooting(observations)...)
	distributions = append(distributions, analysis.CameraBrands(observations))
	return analysis.Result{
		SelectedFolder: absolute,
		Status:         "completed",
		InspectedCount: len(observations),
		Issues:         issues,
		Distributions:  distributions,
	}, nil
}
