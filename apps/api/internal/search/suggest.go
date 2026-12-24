package search

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"pasat/apps/api/internal/dictionary"
	"pasat/apps/api/internal/textmatch"
)

const (
	minSuggestLength    = 2
	minStreetWordLength = 3
	maxWorkSuggestions  = 5
	maxMakeSuggestions  = 4
	maxAreaSuggestions  = 2
	maxStreets          = 3
	maxServices         = 4
)

// TagSuggestion completes the text with a work or a make. Query is the whole new text.
type TagSuggestion struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
	Query string `json:"query"`
}

type ServiceSuggestion struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Address  string `json:"address"`
	Category string `json:"category"`
}

// AddressSuggestion is a district or a street.
type AddressSuggestion struct {
	Kind  string `json:"kind"` // area or street
	Label string `json:"label"`
	Query string `json:"query"`
}

type StreetSuggestion struct {
	Street string
	City   string
}

type Suggestions struct {
	Works     []TagSuggestion     `json:"works"`
	Makes     []TagSuggestion     `json:"makes"`
	Services  []ServiceSuggestion `json:"services"`
	Addresses []AddressSuggestion `json:"addresses"`
}

func (s Suggestions) empty() bool {
	return len(s.Works)+len(s.Makes)+len(s.Services)+len(s.Addresses) == 0
}

// typedForms are the ways to read unfinished words: as typed, on the other keyboard layout,
// by sound, and the last two together ("gekfdcrf" is "пулавска", which is "pulawska").
func typedForms(raw []string) [][]string {
	asTyped := make([]string, len(raw))
	switched := make([]string, len(raw))
	for index, word := range raw {
		asTyped[index] = textmatch.Normalize(word)
		switched[index] = textmatch.Normalize(textmatch.SwitchLayout(word))
	}
	transliterate := func(words []string) []string {
		result := make([]string, len(words))
		for index, word := range words {
			result[index] = textmatch.Transliterate(word)
		}
		return result
	}
	var forms [][]string
	for _, form := range [][]string{asTyped, switched, transliterate(asTyped), transliterate(switched)} {
		// "сход-развал" is two words.
		words := slices.DeleteFunc(strings.Fields(strings.Join(form, " ")), isStopWord)
		if len(words) > 0 && !slices.ContainsFunc(forms, func(known []string) bool { return slices.Equal(known, words) }) {
			forms = append(forms, words)
		}
	}
	return forms
}

const noMatch = 3

// completion tells how well unfinished words match a phrase: 0 its beginning, 1 the beginning of
// a later word, 2 its words in another order. All words but the last are complete.
func completion(typed []string, phrase string) int {
	joined := strings.Join(typed, " ")
	if strings.HasPrefix(phrase, joined) {
		return 0
	}
	if strings.Contains(" "+phrase, " "+joined) {
		return 1
	}
	words := strings.Fields(phrase)
	for index, word := range typed {
		found := slices.ContainsFunc(words, func(candidate string) bool {
			return textmatch.Stem(candidate) == textmatch.Stem(word) || index == len(typed)-1 && strings.HasPrefix(candidate, word)
		})
		if !found {
			return noMatch
		}
	}
	return 2
}

func completeTags(tags []*dictionary.Tag, typed []string, head string, limit int) []TagSuggestion {
	type match struct {
		tag  *dictionary.Tag
		rank int
	}
	var matches []match
	for _, tag := range tags {
		rank := noMatch
		for _, phrase := range tagPhrases(tag) {
			rank = min(rank, completion(typed, phrase))
		}
		if rank < noMatch {
			matches = append(matches, match{tag, rank})
		}
	}
	// Tags come ordered by popularity; those that no service has go last.
	slices.SortStableFunc(matches, func(a, b match) int {
		if (a.tag.ServicesCount == 0) != (b.tag.ServicesCount == 0) {
			if a.tag.ServicesCount == 0 {
				return 1
			}
			return -1
		}
		return a.rank - b.rank
	})
	result := make([]TagSuggestion, 0, limit)
	for _, found := range matches[:min(limit, len(matches))] {
		result = append(result, TagSuggestion{Slug: found.tag.Slug, Label: found.tag.NameRU, Query: strings.TrimSpace(head + " " + found.tag.NameRU)})
	}
	return result
}

func completeAreas(areas []*dictionary.Area, typed []string, head string) []AddressSuggestion {
	result := make([]AddressSuggestion, 0, maxAreaSuggestions)
	for _, area := range areas {
		names := append([]string{area.Name, area.NameRU}, area.Aliases...)
		if len(result) < maxAreaSuggestions && slices.ContainsFunc(names, func(name string) bool {
			return completion(typed, textmatch.Normalize(name)) < noMatch
		}) {
			result = append(result, AddressSuggestion{Kind: "area", Label: area.NameRU + " (" + area.Name + ")", Query: strings.TrimSpace(head + " " + area.NameRU)})
		}
	}
	return result
}

// complete fills the groups that need no database.
func (v *vocabulary) complete(forms [][]string, head string) (Suggestions, bool) {
	for _, typed := range forms {
		// One letter after a finished word would match half of the dictionary.
		if utf8.RuneCountInString(strings.Join(typed, "")) < minSuggestLength {
			continue
		}
		found := Suggestions{
			Works:     completeTags(v.source.Works, typed, head, maxWorkSuggestions),
			Makes:     completeTags(v.source.Makes, typed, head, maxMakeSuggestions),
			Services:  []ServiceSuggestion{},
			Addresses: completeAreas(v.source.Areas, typed, head),
		}
		if !found.empty() {
			return found, true
		}
	}
	return Suggestions{Works: []TagSuggestion{}, Makes: []TagSuggestion{}, Services: []ServiceSuggestion{}, Addresses: []AddressSuggestion{}}, false
}

// Suggest completes the text being typed.
func (s *Service) Suggest(ctx context.Context, text string) (Suggestions, error) {
	raw := strings.Fields(text)
	if len(raw) > maxTokens {
		raw = raw[:maxTokens]
	}
	forms := typedForms(raw)
	if len(forms) == 0 || utf8.RuneCountInString(strings.Join(forms[0], "")) < minSuggestLength {
		return Suggestions{Works: []TagSuggestion{}, Makes: []TagSuggestion{}, Services: []ServiceSuggestion{}, Addresses: []AddressSuggestion{}}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	words, err := s.words(ctx)
	if err != nil {
		return Suggestions{}, err
	}

	result, found := words.complete(forms, "")
	// "замена масла бм": keep the finished words and complete the rest.
	head, tail := "", forms
	for split := 1; split < len(raw) && !found; split++ {
		head, tail = strings.Join(raw[:split], " "), typedForms(raw[split:])
		result, found = words.complete(tail, head)
	}
	if !found && len(raw) > 1 {
		head, tail = strings.Join(raw[:len(raw)-1], " "), typedForms(raw[len(raw)-1:])
	}

	for _, typed := range forms {
		if result.Services, err = s.store.SuggestServices(ctx, typed, maxServices); err != nil {
			return Suggestions{}, err
		}
		if len(result.Services) > 0 {
			break
		}
	}
	if err := s.suggestStreets(ctx, &result, forms, tail, head); err != nil {
		return Suggestions{}, err
	}
	if result.empty() {
		if corrected := words.correctTyped(forms); corrected != nil {
			result, _ = words.complete([][]string{corrected}, "")
		}
	}
	return result, nil
}

func (s *Service) suggestStreets(ctx context.Context, result *Suggestions, whole, tail [][]string, head string) error {
	attempts := []struct {
		forms [][]string
		head  string
	}{{whole, ""}}
	if head != "" && len(result.Works)+len(result.Makes) == 0 {
		attempts = append(attempts, struct {
			forms [][]string
			head  string
		}{tail, head})
	}
	for _, attempt := range attempts {
		for _, typed := range attempt.forms {
			if utf8.RuneCountInString(typed[0]) < minStreetWordLength {
				continue
			}
			streets, err := s.store.SuggestStreets(ctx, typed, maxStreets)
			if err != nil {
				return err
			}
			for _, street := range streets {
				result.Addresses = append(result.Addresses, AddressSuggestion{
					Kind: "street", Label: strings.TrimSuffix(street.Street+", "+street.City, ", "),
					Query: strings.TrimSpace(attempt.head + " " + street.Street),
				})
			}
			if len(streets) > 0 {
				return nil
			}
		}
	}
	return nil
}

// correctTyped fixes mistakes when nothing starts with the typed words.
func (v *vocabulary) correctTyped(forms [][]string) []string {
	for _, typed := range forms {
		corrected := make([]string, len(typed))
		for index, word := range typed {
			if corrected[index] = word; !v.knows(word) {
				corrected[index], _ = v.closest(word)
			}
		}
		if !slices.Contains(corrected, "") {
			return corrected
		}
	}
	return nil
}
