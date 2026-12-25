// Package analysis inspects a local collection and summarizes its metadata.
package analysis

// Issue records a file or folder omitted from an analysis.
type Issue struct {
	Path    string `json:"path"`    // Affected local path.
	Kind    string `json:"kind"`    // Reason category defined by the desktop contract.
	Message string `json:"message"` // Explanation suitable for display.
}

// Category is a known value in a distribution.
type Category struct {
	ID         string  `json:"id"`         // Stable identity within this collection and chart.
	Label      string  `json:"label"`      // Human-readable normalized value.
	Count      int     `json:"count"`      // Number of matching images.
	Percentage float64 `json:"percentage"` // Share of the inspected collection.
}

// Distribution describes one field across all inspected images.
type Distribution struct {
	Kind         string     `json:"kind"`         // Statistic identifier.
	Categories   []Category `json:"categories"`   // Known values and their counts.
	UnknownID    string     `json:"unknownId"`    // Identity of missing or unusable values.
	UnknownCount int        `json:"unknownCount"` // Images without a usable value.
	Denominator  int        `json:"denominator"`  // Total inspected images.
}

// Result contains an in-memory analysis and any skipped items.
type Result struct {
	Revision       string         `json:"revision"`       // Identity of this successful analysis.
	SelectedFolder string         `json:"selectedFolder"` // Selected absolute path.
	Status         string         `json:"status"`         // Completed analysis status.
	InspectedCount int            `json:"inspectedCount"` // Eligible readable images.
	Issues         []Issue        `json:"issues"`         // Skipped or inaccessible items.
	Distributions  []Distribution `json:"distributions"`  // Requested statistics.
}
