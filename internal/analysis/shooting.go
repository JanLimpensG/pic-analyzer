package analysis

import "pic-analyzer/internal/metadata"

// Shooting summarizes ISO, shutter speed, capture month, and image format.
func Shooting(observations []metadata.Observation) []Distribution {
	return []Distribution{
		distribute("iso", observations, func(o metadata.Observation) string { return number(o.ISO, "", "") }),
		distribute("shutterSpeed", observations, func(o metadata.Observation) string { return number(o.ShutterSpeed, "", " s") }),
		distribute("captureMonth", observations, func(o metadata.Observation) string { return o.CaptureMonth }),
		distribute("format", observations, func(o metadata.Observation) string { return o.Format }),
	}
}
