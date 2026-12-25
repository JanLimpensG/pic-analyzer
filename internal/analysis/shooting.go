package analysis

import (
	"math"

	"pic-analyzer/internal/metadata"
)

// Shooting summarizes ISO, shutter speed, capture month, and image format.
func Shooting(observations []metadata.Observation) []Distribution {
	distributions, _ := shootingAssigned(observations)
	return distributions
}

// shootingAssigned builds shooting distributions and per-image category identities.
func shootingAssigned(observations []metadata.Observation) ([]Distribution, map[string][]string) {
	iso, isoIDs := distributeRangesAssigned("iso", observations, func(o metadata.Observation) *float64 { return o.ISO }, []measurementRange{
		{100, "Up to 100"},
		{200, "101 to 200"},
		{400, "201 to 400"},
		{800, "401 to 800"},
		{1600, "801 to 1600"},
		{3200, "1601 to 3200"},
		{6400, "3201 to 6400"},
		{12800, "6401 to 12800"},
		{math.Inf(1), "12801 and above"},
	})
	shutter, shutterIDs := distributeRangesAssigned("shutterSpeed", observations, func(o metadata.Observation) *float64 { return o.ShutterSpeed }, []measurementRange{
		{1.0 / 1000, "Up to 1/1000 s"},
		{1.0 / 500, "1/999 to 1/500 s"},
		{1.0 / 250, "1/499 to 1/250 s"},
		{1.0 / 125, "1/249 to 1/125 s"},
		{1.0 / 60, "1/124 to 1/60 s"},
		{1.0 / 30, "1/59 to 1/30 s"},
		{1, "1/29 to 1 s"},
		{math.Inf(1), "Longer than 1 s"},
	})
	month, monthIDs := distributeAssigned("captureMonth", observations, func(o metadata.Observation) string { return o.CaptureMonth })
	format, formatIDs := distributeAssigned("format", observations, func(o metadata.Observation) string { return o.Format })
	return []Distribution{iso, shutter, month, format}, map[string][]string{
		"iso": isoIDs, "shutterSpeed": shutterIDs, "captureMonth": monthIDs, "format": formatIDs,
	}
}
