package analysis

import (
	"math"
	"sort"
	"strconv"
	"strings"

	"pic-analyzer/internal/metadata"
)

// Equipment summarizes aperture, focal length, lens, and camera values.
func Equipment(observations []metadata.Observation) []Distribution {
	return []Distribution{
		distribute("aperture", observations, func(o metadata.Observation) string { return number(o.Aperture, "f/", "") }),
		distributeRanges("focalLength", observations, func(o metadata.Observation) *float64 { return o.FocalLength }, []measurementRange{
			{15, "<= 15 mm"},
			{20, "> 15 to <= 20 mm"},
			{24, "> 20 to <= 24 mm"},
			{35, "> 24 to <= 35 mm"},
			{50, "> 35 to <= 50 mm"},
			{70, "> 50 to <= 70 mm"},
			{100, "> 70 to <= 100 mm"},
			{200, "> 100 to <= 200 mm"},
			{400, "> 200 to <= 400 mm"},
			{math.Inf(1), "> 400 mm"},
		}),
		distribute("lens", observations, func(o metadata.Observation) string { return o.Lens }),
		distribute("camera", observations, func(o metadata.Observation) string { return o.Camera }),
	}
}

// number formats an available positive measurement for a chart label.
func number(value *float64, prefix, suffix string) string {
	if value == nil || *value <= 0 {
		return ""
	}
	return prefix + strconv.FormatFloat(*value, 'f', -1, 64) + suffix
}

// distribute counts each observation once and calculates its share of the collection.
func distribute(kind string, observations []metadata.Observation, value func(metadata.Observation) string) Distribution {
	counts := make(map[string]int)
	result := Distribution{Kind: kind, Denominator: len(observations), Categories: make([]Category, 0)}
	for _, observation := range observations {
		label := strings.TrimSpace(value(observation))
		if label == "" {
			result.UnknownCount++
			continue
		}
		counts[label]++
	}
	labels := make([]string, 0, len(counts))
	for label := range counts {
		labels = append(labels, label)
	}
	sort.Strings(labels)
	for _, label := range labels {
		result.Categories = append(result.Categories, Category{
			Label: label, Count: counts[label],
			Percentage: float64(counts[label]) * 100 / float64(result.Denominator),
		})
	}
	return result
}
