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
	Percentage float64 `json:"percentage"` // Share of this distribution's denominator.
}

// Distribution describes one field over a collection or filtered subset.
type Distribution struct {
	Kind         string     `json:"kind"`         // Statistic identifier.
	Categories   []Category `json:"categories"`   // Known values and their counts.
	UnknownID    string     `json:"unknownId"`    // Identity of missing or unusable values.
	UnknownCount int        `json:"unknownCount"` // Images without a usable value.
	Denominator  int        `json:"denominator"`  // Number of images in this distribution.
}

// RatingSelection describes one rating criterion; Stars is required only for rated mode.
type RatingSelection struct {
	Mode  string `json:"mode"`
	Stars *int   `json:"stars,omitempty"`
}

// ChartSelection identifies a category from the original collection.
type ChartSelection struct {
	Kind       string `json:"kind"`
	CategoryID string `json:"categoryId"`
	Label      string `json:"label,omitempty"`
}

// RatingView is an atomic rating and chart filter snapshot.
type RatingView struct {
	Revision           string          `json:"revision"`
	Rating             RatingSelection `json:"rating"`
	Chart              *ChartSelection `json:"chart"`
	TotalCount         int             `json:"totalCount"`
	RatingCount        int             `json:"ratingCount"`
	MatchingCount      int             `json:"matchingCount"`
	InvalidRatingCount int             `json:"invalidRatingCount"`
	Distributions      []Distribution  `json:"distributions"`
}

// Result contains an in-memory analysis and any skipped items.
type Result struct {
	Revision       string         `json:"revision"`       // Identity of this successful analysis.
	SelectedFolder string         `json:"selectedFolder"` // Selected absolute path.
	Status         string         `json:"status"`         // Completed analysis status.
	InspectedCount int            `json:"inspectedCount"` // Eligible readable images.
	Issues         []Issue        `json:"issues"`         // Skipped or inaccessible items.
	Distributions  []Distribution `json:"distributions"`  // Requested statistics.
	View           RatingView     `json:"view"`           // Initial no-rating snapshot.
}
