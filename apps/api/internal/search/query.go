package search

import (
	"strings"
	"unicode"
)

var searchTokenSynonyms = map[string]string{
	"бмв":      "bmw",
	"мерседес": "mercedes-benz",
	"рейка":    "реек",
	"рейки":    "реек",
	"рейке":    "реек",
	"рейку":    "реек",
	"рейкой":   "реек",
}

type RadiusFilter struct {
	Latitude     float64
	Longitude    float64
	RadiusMeters float64
}

type Query struct {
	Text              string
	SearchText        string
	Categories        []string
	Tags              []string
	Makes             []string
	PriceCategory     string
	HasPhone          bool
	HasWebsite        bool
	HasAddress        bool
	ExcludeDuplicates bool
	OpenNow           bool
	Radius            *RadiusFilter
	Limit             int
	RawCursor         string
	Cursor            *Cursor
	FilterHash        string
	Weights           Weights
}

func normalizeSearchQuery(value string) string {
	tokens := strings.Fields(value)
	normalized := make([]string, 0, len(tokens))
	for _, token := range tokens {
		token = strings.ToLower(strings.TrimFunc(token, unicode.IsPunct))
		if token == "" {
			continue
		}
		if synonym, ok := searchTokenSynonyms[token]; ok {
			token = synonym
		}
		normalized = append(normalized, token)
	}
	return strings.Join(normalized, " ")
}
