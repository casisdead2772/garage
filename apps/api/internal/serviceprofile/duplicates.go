package serviceprofile

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

const (
	nearbyMeters           = 1500
	sameCityMeters         = 15000
	duplicateNameThreshold = 0.5
	maxDuplicates          = 5
)

// DuplicatePoint is an existing card that may be the service being added.
type DuplicatePoint struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Address  string `json:"address"`
	City     string `json:"city"`
	// Reason is "phone" or "name".
	Reason string `json:"reason"`
	score  float64
}

// FindDuplicates looks for the same number anywhere and for a similar name
// nearby. With approximate coordinates "nearby" is the whole city.
func (s *Store) FindDuplicates(ctx context.Context, db querier, input adminCreatePointInput, approximate bool) ([]DuplicatePoint, error) {
	radius := nearbyMeters
	if approximate {
		radius = sameCityMeters
	}
	rows, err := db.Query(ctx, `
		SELECT s.id::text, s.name, COALESCE(s.name_ru, ''), s.category, COALESCE(s.address, ''), s.city,
			EXISTS (SELECT 1 FROM service_point_phones p WHERE p.auto_service_point_id = s.id AND p.phone = $1)
		FROM auto_service_points s
		WHERE s.is_active AND (
			s.id IN (SELECT auto_service_point_id FROM service_point_phones WHERE phone = $1)
			OR ST_DWithin(s.location, ST_SetSRID(ST_MakePoint($2, $3), 4326)::geography, $4)
			OR ('approximate_location' = ANY (s.quality_flags) AND lower(s.city) = lower($5))
		)
	`, input.Phone, *input.Longitude, *input.Latitude, radius, input.City)
	if err != nil {
		return nil, fmt.Errorf("find duplicate service points: %w", err)
	}
	defer rows.Close()

	items := make([]DuplicatePoint, 0)
	for rows.Next() {
		var item DuplicatePoint
		var nameRU string
		var samePhone bool
		if err := rows.Scan(&item.ID, &item.Name, &nameRU, &item.Category, &item.Address, &item.City, &samePhone); err != nil {
			return nil, fmt.Errorf("scan duplicate service point: %w", err)
		}
		item.score = max(nameSimilarity(input.Name, item.Name), nameSimilarity(input.Name, nameRU))
		if nameRU != "" {
			item.Name = nameRU
		}
		switch {
		case samePhone:
			item.Reason = "phone"
			item.score++
		case item.score >= duplicateNameThreshold:
			item.Reason = "name"
		default:
			continue
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate duplicate service points: %w", err)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].score > items[j].score })
	if len(items) > maxDuplicates {
		items = items[:maxDuplicates]
	}
	return items, nil
}

var plainLetters = strings.NewReplacer(
	"ą", "a", "ć", "c", "ę", "e", "ł", "l", "ń", "n", "ó", "o", "ś", "s", "ź", "z", "ż", "z", "ё", "е",
)

// Words that many services share: they must not make two names similar.
var commonNameWords = map[string]bool{
	"auto": true, "car": true, "serwis": true, "service": true, "warsztat": true, "garage": true, "centrum": true,
	"авто": true, "автосервис": true, "сервис": true, "сто": true, "автомойка": true, "мойка": true,
	"шиномонтаж": true, "гараж": true, "центр": true,
}

func nameWords(name string) []string {
	words := strings.FieldsFunc(plainLetters.Replace(strings.ToLower(name)), func(char rune) bool {
		return !unicode.IsLetter(char) && !unicode.IsDigit(char)
	})
	distinctive := make([]string, 0, len(words))
	for _, word := range words {
		if !commonNameWords[word] {
			distinctive = append(distinctive, word)
		}
	}
	if len(distinctive) == 0 {
		return words
	}
	return distinctive
}

// nameSimilarity is the share of common three-letter pieces, from 0 to 1.
func nameSimilarity(left, right string) float64 {
	a, b := trigrams(nameWords(left)), trigrams(nameWords(right))
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	common := 0
	for piece := range a {
		if b[piece] {
			common++
		}
	}
	return float64(common) / float64(len(a)+len(b)-common)
}

func trigrams(words []string) map[string]bool {
	pieces := make(map[string]bool)
	for _, word := range words {
		runes := []rune("  " + word + " ")
		for index := 0; index+3 <= len(runes); index++ {
			pieces[string(runes[index:index+3])] = true
		}
	}
	return pieces
}
