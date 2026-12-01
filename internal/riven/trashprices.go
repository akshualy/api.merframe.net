package riven

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
)

type weeklyTrades struct {
	Compatibility *string `json:"compatibility"`
	Median        float64 `json:"median"`
}

var bareKey = regexp.MustCompile(`([{,]\s*)(\w+):`)

// trashPrices maps weapon slug to the lower of the median trades. The file is served as a JavaScript literal with bare keys and single quotes.
func trashPrices(weekly string, weapons []Weapon) (map[string]int, error) {
	document := strings.ReplaceAll(bareKey.ReplaceAllString(weekly, `$1"$2":`), "'", `"`)
	var trades []weeklyTrades
	if err := json.Unmarshal([]byte(document), &trades); err != nil {
		return nil, fmt.Errorf("decoding the weekly riven trades: %w", err)
	}

	slugs := make(map[string]string, len(weapons))
	for _, weapon := range weapons {
		slugs[strings.ToLower(weapon.Name)] = weapon.Slug
	}

	prices := map[string]int{}
	for _, entry := range trades {
		if entry.Compatibility == nil {
			continue
		}

		slug, listed := slugs[strings.ToLower(*entry.Compatibility)]
		if !listed {
			continue
		}

		median := int(math.Round(entry.Median))
		if price, priced := prices[slug]; !priced || median < price {
			prices[slug] = median
		}
	}
	return prices, nil
}
