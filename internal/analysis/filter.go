package analysis

import "fmt"

// FilteredView is a consistent set of distributions for one selected category.
type FilteredView struct {
	Revision      string         `json:"revision"`
	ChartKind     string         `json:"chartKind"`
	CategoryID    string         `json:"categoryId"`
	MatchingCount int            `json:"matchingCount"`
	TotalCount    int            `json:"totalCount"`
	Distributions []Distribution `json:"distributions"`
}

// Filter summarizes matching observations while keeping the source chart unfiltered.
func (c *Collection) Filter(revision, kind, categoryID string) (FilteredView, error) {
	var source *Distribution
	for i := range c.distributions {
		if c.distributions[i].Kind == kind {
			source = &c.distributions[i]
			break
		}
	}
	if source == nil {
		return FilteredView{}, fmt.Errorf("unknown chart: %s", kind)
	}
	valid := categoryID == source.UnknownID && source.UnknownCount > 0
	for _, category := range source.Categories {
		if category.ID == categoryID && category.Count > 0 {
			valid = true
			break
		}
	}
	if !valid {
		return FilteredView{}, fmt.Errorf("unknown or empty category for %s", kind)
	}
	matches := make([]int, 0)
	for index, id := range c.assignments[kind] {
		if id == categoryID {
			matches = append(matches, index)
		}
	}
	view := FilteredView{
		Revision: revision, ChartKind: kind, CategoryID: categoryID,
		MatchingCount: len(matches), TotalCount: len(c.observations),
		Distributions: make([]Distribution, 0, len(c.distributions)),
	}
	for _, full := range c.distributions {
		if full.Kind == kind {
			view.Distributions = append(view.Distributions, full)
			continue
		}
		counts := make(map[string]int)
		for _, index := range matches {
			counts[c.assignments[full.Kind][index]]++
		}
		filtered := Distribution{
			Kind: full.Kind, UnknownID: full.UnknownID, Denominator: len(matches),
			UnknownCount: counts[full.UnknownID], Categories: make([]Category, 0),
		}
		for _, category := range full.Categories {
			if count := counts[category.ID]; count > 0 {
				category.Count = count
				category.Percentage = float64(count) * 100 / float64(len(matches))
				filtered.Categories = append(filtered.Categories, category)
			}
		}
		view.Distributions = append(view.Distributions, filtered)
	}
	return view, nil
}
