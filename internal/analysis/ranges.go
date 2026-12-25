package analysis

import (
	"math"
	"sort"

	"pic-analyzer/internal/metadata"
)

// measurementRange describes an interval ending at an inclusive upper bound.
type measurementRange struct {
	upper float64
	label string
}

// distributeRangesAssigned groups valid measurements in their defined range order.
func distributeRangesAssigned(kind string, observations []metadata.Observation, value func(metadata.Observation) *float64, ranges []measurementRange) (Distribution, []string) {
	result, assignments := distributeAssigned(kind, observations, func(observation metadata.Observation) string {
		return rangeLabel(value(observation), ranges)
	})
	order := make(map[string]int, len(ranges))
	for index, interval := range ranges {
		order[interval.label] = index
	}
	sort.Slice(result.Categories, func(i, j int) bool {
		return order[result.Categories[i].Label] < order[result.Categories[j].Label]
	})
	return result, assignments
}

// rangeLabel returns the matching inclusive range or an empty label for invalid values.
func rangeLabel(measurement *float64, ranges []measurementRange) string {
	if measurement == nil || *measurement <= 0 || math.IsNaN(*measurement) || math.IsInf(*measurement, 0) {
		return ""
	}
	for _, interval := range ranges {
		if *measurement <= interval.upper {
			return interval.label
		}
	}
	return ""
}
