package analysis

import "pic-analyzer/internal/metadata"

// Collection retains the categorized metadata from one successful scan.
type Collection struct {
	observations  []metadata.Observation
	distributions []Distribution
	assignments   map[string][]string
}

// NewCollection classifies each observation using the same rules as the existing charts.
func NewCollection(observations []metadata.Observation) *Collection {
	equipment, assignments := equipmentAssigned(observations)
	shooting, shootingIDs := shootingAssigned(observations)
	for kind, ids := range shootingIDs {
		assignments[kind] = ids
	}
	brands, brandIDs := cameraBrandsAssigned(observations)
	assignments["cameraBrand"] = brandIDs
	distributions := append(equipment, shooting...)
	distributions = append(distributions, brands)
	return &Collection{
		observations:  append([]metadata.Observation(nil), observations...),
		distributions: distributions, assignments: assignments,
	}
}

// Distributions returns the complete collection's categorized statistics.
func (c *Collection) Distributions() []Distribution {
	return c.distributions
}
