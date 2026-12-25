package analysis

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"pic-analyzer/internal/metadata"
)

// Equipment summarizes aperture, focal length, lens, and camera values.
func Equipment(observations []metadata.Observation) []Distribution {
	distributions, _ := equipmentAssigned(observations)
	return distributions
}

// equipmentAssigned builds equipment distributions and per-image category identities.
func equipmentAssigned(observations []metadata.Observation) ([]Distribution, map[string][]string) {
	aperture, apertureIDs := distributeAssigned("aperture", observations, func(o metadata.Observation) string { return number(o.Aperture, "f/", "") })
	focal, focalIDs := distributeRangesAssigned("focalLength", observations, func(o metadata.Observation) *float64 { return o.FocalLength }, []measurementRange{
		{15, "Up to 15 mm"},
		{20, "16 to 20 mm"},
		{24, "21 to 24 mm"},
		{35, "25 to 35 mm"},
		{50, "36 to 50 mm"},
		{70, "51 to 70 mm"},
		{100, "71 to 100 mm"},
		{200, "101 to 200 mm"},
		{400, "201 to 400 mm"},
		{math.Inf(1), "401 mm and above"},
	})
	lens, lensIDs := distributeEquipmentAssigned("lens", observations, func(o metadata.Observation) (string, string) { return o.LensManufacturer, o.Lens })
	camera, cameraIDs := distributeEquipmentAssigned("camera", observations, func(o metadata.Observation) (string, string) { return o.Manufacturer, o.Camera })
	return []Distribution{aperture, focal, lens, camera}, map[string][]string{
		"aperture": apertureIDs, "focalLength": focalIDs, "lens": lensIDs, "camera": cameraIDs,
	}
}

// CameraBrands counts normalized recorded camera manufacturers without inferring missing ones.
func CameraBrands(observations []metadata.Observation) Distribution {
	result, _ := cameraBrandsAssigned(observations)
	return result
}

// cameraBrandsAssigned pairs normalized brand counts with per-image identities.
func cameraBrandsAssigned(observations []metadata.Observation) (Distribution, []string) {
	return distributeAssigned("cameraBrand", observations, func(o metadata.Observation) string {
		return normalizeCameraManufacturer(o.Manufacturer)
	})
}

// distributeEquipmentAssigned keeps manufacturer/model identities distinct from their labels.
func distributeEquipmentAssigned(kind string, observations []metadata.Observation, value func(metadata.Observation) (string, string)) (Distribution, []string) {
	type identity struct{ manufacturer, model string }
	type group struct {
		label, manufacturer string
		count               int
	}
	groups := make(map[identity]*group)
	result := Distribution{Kind: kind, UnknownID: unknownCategoryID, Denominator: len(observations), Categories: make([]Category, 0)}
	assignments := make([]string, len(observations))
	for index, observation := range observations {
		manufacturer, model := value(observation)
		manufacturer, model = strings.TrimSpace(manufacturer), strings.TrimSpace(model)
		if model == "" {
			result.UnknownCount++
			assignments[index] = unknownCategoryID
			continue
		}
		if normalized := normalizeCameraManufacturer(manufacturer); normalized != "" {
			manufacturer = normalized
		}
		if manufacturer != "" && len(model) > len(manufacturer) &&
			strings.EqualFold(model[:len(manufacturer)], manufacturer) &&
			model[len(manufacturer)] == ' ' {
			model = strings.TrimSpace(model[len(manufacturer):])
		}
		key := identity{strings.ToLower(manufacturer), strings.ToLower(model)}
		assignments[index] = "e:" + strconv.Itoa(len(key.manufacturer)) + ":" + key.manufacturer + key.model
		if groups[key] == nil {
			label := model
			if manufacturer != "" && !containsManufacturer(model, manufacturer) {
				label = manufacturer + " " + model
			}
			if strings.EqualFold(label, "Unknown") {
				label += " (recorded value)"
			}
			groups[key] = &group{label: label, manufacturer: manufacturer}
		}
		groups[key].count++
	}
	labelCounts := make(map[string]int)
	keys := make([]identity, 0, len(groups))
	for key, g := range groups {
		labelCounts[strings.ToLower(g.label)]++
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].manufacturer != keys[j].manufacturer {
			return keys[i].manufacturer < keys[j].manufacturer
		}
		return keys[i].model < keys[j].model
	})
	used := make(map[string]bool)
	for _, key := range keys {
		g := groups[key]
		label := g.label
		if labelCounts[strings.ToLower(label)] > 1 {
			maker := g.manufacturer
			if maker == "" {
				maker = "manufacturer unknown"
			}
			label += " (" + maker + ")"
		}
		base := label
		for suffix := 2; used[strings.ToLower(label)]; suffix++ {
			label = base + " (#" + strconv.Itoa(suffix) + ")"
		}
		used[strings.ToLower(label)] = true
		result.Categories = append(result.Categories, Category{
			ID:    "e:" + strconv.Itoa(len(key.manufacturer)) + ":" + key.manufacturer + key.model,
			Label: label, Count: g.count,
			Percentage: float64(g.count) * 100 / float64(result.Denominator),
		})
	}
	sort.Slice(result.Categories, func(i, j int) bool {
		return result.Categories[i].Label < result.Categories[j].Label
	})
	return result, assignments
}

// containsManufacturer checks whole words so a brand in a model name is not repeated.
func containsManufacturer(model, manufacturer string) bool {
	words := func(text string) string {
		parts := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r)
		})
		return " " + strings.Join(parts, " ") + " "
	}
	return strings.Contains(words(model), words(manufacturer))
}

// number formats an available positive measurement for a chart label.
func number(value *float64, prefix, suffix string) string {
	if value == nil || *value <= 0 {
		return ""
	}
	return prefix + strconv.FormatFloat(*value, 'f', -1, 64) + suffix
}

const unknownCategoryID = "u"

// distributeAssigned counts each observation once and retains its category identity.
func distributeAssigned(kind string, observations []metadata.Observation, value func(metadata.Observation) string) (Distribution, []string) {
	counts := make(map[string]int)
	result := Distribution{Kind: kind, UnknownID: unknownCategoryID, Denominator: len(observations), Categories: make([]Category, 0)}
	assignments := make([]string, len(observations))
	for index, observation := range observations {
		label := strings.TrimSpace(value(observation))
		if label == "" {
			result.UnknownCount++
			assignments[index] = unknownCategoryID
			continue
		}
		assignments[index] = "k:" + label
		counts[label]++
	}
	labels := make([]string, 0, len(counts))
	for label := range counts {
		labels = append(labels, label)
	}
	sort.Strings(labels)
	for _, label := range labels {
		result.Categories = append(result.Categories, Category{
			ID: "k:" + label, Label: label, Count: counts[label],
			Percentage: float64(counts[label]) * 100 / float64(result.Denominator),
		})
	}
	return result, assignments
}
