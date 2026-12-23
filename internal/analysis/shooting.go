package analysis

import (
	"math"

	"pic-analyzer/internal/metadata"
)

// Shooting summarizes ISO, shutter speed, capture month, and image format.
func Shooting(observations []metadata.Observation) []Distribution {
	return []Distribution{
		distribute("iso", observations, func(o metadata.Observation) string { return number(o.ISO, "", "") }),
		distributeRanges("shutterSpeed", observations, func(o metadata.Observation) *float64 { return o.ShutterSpeed }, []measurementRange{
			{1.0 / 1000, "Up to 1/1000 s"},
			{1.0 / 500, "1/999 to 1/500 s"},
			{1.0 / 250, "1/499 to 1/250 s"},
			{1.0 / 125, "1/249 to 1/125 s"},
			{1.0 / 60, "1/124 to 1/60 s"},
			{1.0 / 30, "1/59 to 1/30 s"},
			{1, "1/29 to 1 s"},
			{math.Inf(1), "Longer than 1 s"},
		}),
		distribute("captureMonth", observations, func(o metadata.Observation) string { return o.CaptureMonth }),
		distribute("format", observations, func(o metadata.Observation) string { return o.Format }),
	}
}
