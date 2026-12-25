package analysis

import (
	"fmt"

	"pic-analyzer/internal/metadata"
)

// View calculates a consistent rating baseline and optional chart intersection.
func (c *Collection) View(revision string, rating RatingSelection, chart *ChartSelection) (RatingView, error) {
	switch rating.Mode {
	case "any", "unrated":
		if rating.Stars != nil {
			return RatingView{}, fmt.Errorf("stars are only allowed for a rated selection")
		}
	case "rated":
		if rating.Stars == nil || *rating.Stars < 1 || *rating.Stars > 5 {
			return RatingView{}, fmt.Errorf("select a rating between one and five stars")
		}
	default:
		return RatingView{}, fmt.Errorf("unknown rating selection: %s", rating.Mode)
	}

	var selected *ChartSelection
	if chart != nil {
		for _, distribution := range c.distributions {
			if distribution.Kind != chart.Kind {
				continue
			}
			if distribution.UnknownID == chart.CategoryID && distribution.UnknownCount > 0 {
				selected = &ChartSelection{Kind: chart.Kind, CategoryID: chart.CategoryID, Label: "Unknown"}
			}
			for _, category := range distribution.Categories {
				if category.ID == chart.CategoryID && category.Count > 0 {
					selected = &ChartSelection{Kind: chart.Kind, CategoryID: chart.CategoryID, Label: category.Label}
				}
			}
		}
		if selected == nil {
			return RatingView{}, fmt.Errorf("unknown chart category")
		}
	}

	baseline, matches := make([]int, 0), make([]int, 0)
	invalid := 0
	for index, obs := range c.observations {
		switch obs.Rating.State {
		case metadata.RatingUnrated, metadata.RatingInvalid:
			if obs.Rating.Stars != 0 {
				return RatingView{}, fmt.Errorf("invalid stored rating")
			}
		case metadata.RatingRated:
			if obs.Rating.Stars < 1 || obs.Rating.Stars > 5 {
				return RatingView{}, fmt.Errorf("invalid stored rating")
			}
		default:
			return RatingView{}, fmt.Errorf("unknown stored rating state")
		}
		if obs.Rating.State == metadata.RatingInvalid {
			invalid++
		}
		matched := rating.Mode == "any" ||
			(rating.Mode == "unrated" && obs.Rating.State == metadata.RatingUnrated) ||
			(rating.Mode == "rated" && obs.Rating.State == metadata.RatingRated && obs.Rating.Stars == *rating.Stars)
		if !matched {
			continue
		}
		baseline = append(baseline, index)
		if selected == nil || c.assignments[selected.Kind][index] == selected.CategoryID {
			matches = append(matches, index)
		}
	}
	view := RatingView{
		Revision: revision, Rating: rating, Chart: selected, TotalCount: len(c.observations),
		RatingCount: len(baseline), MatchingCount: len(matches), InvalidRatingCount: invalid,
		Distributions: make([]Distribution, 0, len(c.distributions)),
	}
	for _, full := range c.distributions {
		indexes := matches
		if selected != nil && selected.Kind == full.Kind {
			indexes = baseline
		}
		counts := make(map[string]int)
		for _, index := range indexes {
			counts[c.assignments[full.Kind][index]]++
		}
		filtered := Distribution{
			Kind: full.Kind, UnknownID: full.UnknownID, Denominator: len(indexes),
			UnknownCount: counts[full.UnknownID], Categories: make([]Category, 0),
		}
		for _, category := range full.Categories {
			if count := counts[category.ID]; count > 0 {
				category.Count = count
				category.Percentage = float64(count) * 100 / float64(len(indexes))
				filtered.Categories = append(filtered.Categories, category)
			}
		}
		view.Distributions = append(view.Distributions, filtered)
	}
	return view, nil
}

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
	view, err := c.View(revision, RatingSelection{Mode: "any"}, &ChartSelection{Kind: kind, CategoryID: categoryID})
	if err != nil {
		return FilteredView{}, err
	}
	return FilteredView{
		Revision: revision, ChartKind: kind, CategoryID: categoryID,
		MatchingCount: view.MatchingCount, TotalCount: view.TotalCount, Distributions: view.Distributions,
	}, nil
}
