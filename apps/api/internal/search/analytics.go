package search

import (
	"context"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"

	"pasat/apps/api/internal/textmatch"
)

const (
	recordTimeout = 2 * time.Second
	// Above this many events in flight new ones are lost: statistics must not slow the search down.
	maxRecording = 16
	// Larger pages are full lists for the map and the sitemap, a repeat of a search already recorded.
	maxRecordedLimit = 200
)

// record saves what was asked and how many services were found, without waiting for the database.
func (s *Service) record(ctx context.Context, query Query, page Page) {
	if query.Text == "" || query.RawCursor != "" || query.Limit > maxRecordedLimit {
		return
	}
	properties := searchProperties(query, page)
	select {
	case s.recording <- struct{}{}:
	default:
		return
	}
	go func() {
		defer func() { <-s.recording }()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
		defer cancel()
		if err := s.store.RecordSearch(ctx, properties); err != nil {
			slog.WarnContext(ctx, "record search event", "error", err)
		}
	}()
}

func searchProperties(query Query, page Page) map[string]any {
	properties := map[string]any{"total": page.Total}
	personal := looksPersonal(query.Text)
	var understood []string
	if page.Interpretation != nil {
		for _, part := range page.Interpretation.Parts {
			personal = personal || part.Type == PartPhone
			if len(part.Slugs) > 0 {
				understood = append(understood, part.Type+":"+strings.Join(part.Slugs, "|"))
			} else {
				understood = append(understood, strings.TrimSuffix(part.Type+":"+part.Value, ":"))
			}
		}
	}
	if personal {
		properties["query_dropped"] = true
	} else {
		properties["query"] = query.Text
	}
	if len(understood) > 0 {
		properties["understood"] = understood
	}
	if page.Relaxed != nil {
		properties["relaxed"] = page.Relaxed.Type
	}
	return properties
}

var (
	vinPattern = regexp.MustCompile(`^[a-hj-npr-z0-9]{17}$`)
	// Polish plates: two or three letters of the district, then four or five characters. Also "1234 AB-7".
	platePattern        = regexp.MustCompile(`^[a-z]{1,3}[a-z0-9]{3,5}$`)
	numberFirstPattern  = regexp.MustCompile(`^[0-9]{4}[a-z]{2}[0-9]?$`)
	letterPrefixPattern = regexp.MustCompile(`^[a-z]+`)
)

// Letters that look the same in both alphabets: a plate may be typed in Cyrillic.
var lookalikes = strings.NewReplacer(
	"а", "a", "в", "b", "е", "e", "к", "k", "м", "m", "н", "h", "о", "o", "р", "p", "с", "c", "т", "t", "у", "y", "х", "x", "и", "i",
)

// looksPersonal errs on the side of dropping the text: a lost query costs little.
func looksPersonal(text string) bool {
	if strings.Contains(text, "@") {
		return true
	}
	digits := 0
	for _, letter := range text {
		if letter >= '0' && letter <= '9' {
			digits++
		}
	}
	if digits >= 7 {
		return true
	}
	words := strings.Fields(lookalikes.Replace(textmatch.Normalize(text)))
	for start := range words {
		// A plate or a VIN may be typed with spaces.
		joined := ""
		for _, word := range words[start:min(len(words), start+4)] {
			joined += word
			if vinPattern.MatchString(joined) && textmatch.HasDigit(joined) || numberFirstPattern.MatchString(joined) {
				return true
			}
			if platePattern.MatchString(joined) && countDigits(joined) >= 2 && !knownModel(joined) {
				return true
			}
		}
	}
	return false
}

func countDigits(word string) int {
	count := 0
	for _, letter := range word {
		if letter >= '0' && letter <= '9' {
			count++
		}
	}
	return count
}

// knownModel keeps "bmw 320" and "kia 2016", which have the shape of a plate.
func knownModel(word string) bool {
	return slices.Contains([]string{"bmw", "vw", "kia", "mb", "ds", "byd", "mg", "rav"}, letterPrefixPattern.FindString(word))
}
