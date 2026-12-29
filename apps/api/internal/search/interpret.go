package search

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"pasat/apps/api/internal/dictionary"
	"pasat/apps/api/internal/textmatch"
)

// Presence says where a word occurs in the data of services.
type Presence struct {
	Name    bool // name or brand
	Address bool
	Other   bool // description or offer
	Prefix  bool // only as the beginning of a longer word
}

func (p Presence) exact() bool {
	return (p.Name || p.Address || p.Other) && !p.Prefix
}

func (p Presence) any() bool {
	return p.Name || p.Address || p.Other
}

// Option is one meaning of an ambiguous word. Query is the text with this meaning written out.
type Option struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
	Query string `json:"query"`
}

// Part is a recognised piece of the text.
type Part struct {
	Type string `json:"type"`
	// Value is the condition or category code. Labels of these belong to the client.
	Value string `json:"value,omitempty"`
	// Label is the name of a work, make or area, or the words themselves.
	Label   string   `json:"label"`
	Text    string   `json:"text"`
	Slugs   []string `json:"slugs,omitempty"`
	Options []Option `json:"options,omitempty"`
	// QueryWithout is the query text without this part, ready to search again.
	QueryWithout string `json:"query_without"`
	// LikelyCause is set when the work was guessed from a symptom. It completes "Похоже на ...".
	LikelyCause string `json:"likely_cause,omitempty"`

	apply func(*Plan)
}

type Interpretation struct {
	Parts []Part `json:"parts"`
	// Corrected is the text after fixing mistakes, the keyboard layout or transliteration. Empty if nothing changed.
	Corrected string `json:"corrected,omitempty"`
	// Ignored lists words that were understood but do not affect the result, such as a model or a year.
	Ignored []string `json:"ignored,omitempty"`
	// NeedsLocation is set when "рядом" was asked without coordinates.
	NeedsLocation bool `json:"needs_location,omitempty"`
	// OpenToday is set when nobody has free time today and the services open today are shown instead.
	OpenToday bool `json:"open_today,omitempty"`

	name    string
	cheap   bool
	near    bool
	dropped int
}

// Lookup is the part of the store that knows which words services use.
type Lookup interface {
	Words(ctx context.Context, words []string) (map[string]Presence, error)
	SimilarWords(ctx context.Context, words []string) (map[string]string, error)
}

type token struct {
	raw        string
	start, end int
	word       string // normalized as typed
	resolved   string // after correction
	presence   Presence
	part       int // index of the part that uses it, or -1
	ignored    bool
}

func (t *token) stem() string { return textmatch.Stem(t.resolved) }

const (
	maxTokens = 24
	// Names are foreign words, often written by ear, so they may differ more than words of the dictionary.
	maxNameDistance = 3.5
)

// tokenize keeps the position of every word, so that a part can be cut out of the original text.
func (v *vocabulary) tokenize(text string) []*token {
	var tokens []*token
	add := func(start, end int, word string) {
		if word != "" && len(tokens) < maxTokens {
			tokens = append(tokens, &token{raw: text[start:end], start: start, end: end, word: word, part: -1})
		}
	}
	for position := 0; position < len(text); {
		letter, size := utf8.DecodeRuneInString(text[position:])
		if unicode.IsSpace(letter) {
			position += size
			continue
		}
		end := position
		for end < len(text) {
			letter, size = utf8.DecodeRuneInString(text[end:])
			if unicode.IsSpace(letter) {
				break
			}
			end += size
		}
		chunk := text[position:end]
		// On the other keyboard layout some letters are punctuation: "ibyjvjynf;" is "шиномонтаж".
		if switched := textmatch.Normalize(textmatch.SwitchLayout(chunk)); strings.ContainsAny(chunk, "[];',.`") &&
			!strings.Contains(switched, " ") && v.knows(switched) && !v.knowsAll(textmatch.Normalize(chunk)) {
			add(position, end, textmatch.Normalize(chunk))
			if count := len(tokens); count > 0 {
				tokens[count-1].word = strings.ReplaceAll(tokens[count-1].word, " ", "")
				tokens[count-1].resolved = switched
			}
			position = end
			continue
		}
		wordStart := -1
		for offset, letter := range chunk {
			inWord := unicode.IsLetter(letter) || unicode.IsDigit(letter) || unicode.Is(unicode.Mn, letter)
			if inWord && wordStart < 0 {
				wordStart = offset
			}
			if !inWord && wordStart >= 0 {
				add(position+wordStart, position+offset, textmatch.Normalize(chunk[wordStart:offset]))
				wordStart = -1
			}
		}
		if wordStart >= 0 {
			add(position+wordStart, end, textmatch.Normalize(chunk[wordStart:]))
		}
		position = end
	}
	return tokens
}

func (v *vocabulary) knowsAll(normalized string) bool {
	return !slices.ContainsFunc(strings.Fields(normalized), func(word string) bool { return !v.knows(word) })
}

var (
	phonePattern = regexp.MustCompile(`^(?:(?:телефон|тел|phone)\.?:?\s*)?[+(\d][\d\s().\-]*$`)
	nonDigits    = regexp.MustCompile(`\D`)
)

const (
	minPhoneDigits      = 5
	nationalPhoneDigits = 9
)

// phoneSuffix returns the digits of a query that is a phone number. Only the last nine are
// compared, so the country code and its spelling do not matter.
func phoneSuffix(text string) string {
	if !phonePattern.MatchString(strings.ToLower(strings.TrimSpace(text))) {
		return ""
	}
	digits := nonDigits.ReplaceAllString(text, "")
	if len(digits) < minPhoneDigits {
		return ""
	}
	return digits[max(0, len(digits)-nationalPhoneDigits):]
}

func variants(t *token) []string {
	switched := textmatch.Normalize(textmatch.SwitchLayout(t.raw))
	candidates := []string{switched, textmatch.Transliterate(t.word), textmatch.Transliterate(switched)}
	result := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate != "" && candidate != t.word && !strings.Contains(candidate, " ") && !slices.Contains(result, candidate) {
			result = append(result, candidate)
		}
	}
	return result
}

// resolve replaces misspelled words. A word that the dictionary or any service uses is never
// "corrected" into a more popular one.
func (v *vocabulary) resolve(ctx context.Context, lookup Lookup, tokens []*token) error {
	var words []string
	for _, t := range tokens {
		if isStopWord(t.word) {
			t.resolved = t.word
			continue
		}
		words = append(words, t.word)
		if t.resolved != "" {
			words = append(words, t.resolved)
		} else if !v.knows(t.word) {
			words = append(words, variants(t)...)
		}
	}
	if len(words) == 0 {
		return nil
	}
	presence, err := lookup.Words(ctx, words)
	if err != nil {
		return err
	}
	var unknown []string
	distances := make(map[*token]float64)
	for _, t := range tokens {
		if t.resolved == "" {
			t.resolved, distances[t] = v.resolveWord(t, presence)
		}
		// A name of a service may be closer than a distant word of the dictionary.
		if distances[t] >= 1 && len([]rune(t.word)) >= 4 && !textmatch.HasDigit(t.word) {
			unknown = append(append(unknown, t.word), variants(t)...)
		}
	}
	if len(unknown) > 0 {
		similar, err := lookup.SimilarWords(ctx, unknown)
		if err != nil {
			return err
		}
		var corrected []string
		for _, t := range tokens {
			for _, candidate := range append([]string{t.word}, variants(t)...) {
				if word := similar[candidate]; word != "" && textmatch.Distance(candidate, word) < distances[t] {
					t.resolved, distances[t] = word, textmatch.Distance(candidate, word)
					corrected = append(corrected, word)
				}
			}
		}
		if len(corrected) > 0 {
			found, err := lookup.Words(ctx, corrected)
			if err != nil {
				return err
			}
			for word, where := range found {
				presence[word] = where
			}
		}
	}
	for _, t := range tokens {
		if t.resolved == "" {
			t.resolved = t.word
		}
		t.presence = presence[t.resolved]
	}
	return nil
}

// resolveWord returns the corrected word and how far it is from the typed one. An unknown word
// comes back empty with the largest distance a similar name may have.
func (v *vocabulary) resolveWord(t *token, presence map[string]Presence) (string, float64) {
	if v.knows(t.word) || presence[t.word].exact() {
		return t.word, 0
	}
	alternatives := variants(t)
	for _, candidate := range alternatives {
		if v.knows(candidate) {
			return candidate, 0
		}
	}
	for _, candidate := range alternatives {
		if presence[candidate].exact() {
			return candidate, 0
		}
	}
	for _, candidate := range append([]string{t.word}, alternatives...) {
		if presence[candidate].any() {
			return candidate, 0
		}
	}
	best, bestDistance := "", 0.0
	for _, candidate := range append([]string{t.word}, alternatives...) {
		if word, distance := v.closest(candidate); word != "" && (best == "" || distance < bestDistance) {
			best, bestDistance = word, distance
		}
	}
	if best == "" {
		return "", maxNameDistance
	}
	return best, bestDistance
}

type interpreter struct {
	*vocabulary
	text   string
	tokens []*token
	parts  []Part
}

// Interpret splits the text into conditions. Words are taken in this order: makes, conditions,
// kinds of services and areas of several words; the same of one word; then works among what is
// left, so that "замена масла bmw акпп" still reads as one work.
func (v *vocabulary) Interpret(ctx context.Context, lookup Lookup, text string) (*Interpretation, error) {
	in := &interpreter{vocabulary: v, text: text}
	if digits := phoneSuffix(text); digits != "" {
		return &Interpretation{dropped: -1, Parts: []Part{{
			Type: PartPhone, Label: strings.TrimSpace(text), Text: text,
			apply: func(plan *Plan) { plan.PhoneSuffix = digits },
		}}}, nil
	}
	in.tokens = v.tokenize(text)
	if err := v.resolve(ctx, lookup, in.tokens); err != nil {
		return nil, err
	}
	conditions := []string{PartMake, PartToday, PartHours, PartCheap, PartNear}
	in.match(append(conditions, PartCategory, PartArea), 2, v.maxLength)
	in.match(append(conditions, PartArea), 1, 1)
	in.matchSymptom()
	in.match([]string{PartWork}, 1, v.maxLength)
	in.dropGuess()
	in.match([]string{PartCategory}, 1, 1)
	// "сервис bmw замена масла": the work says more than the kind of service.
	if in.has(PartWork) {
		in.discard(PartCategory)
	}
	in.matchRest()
	if len(in.parts) == 0 {
		// Punctuation or prepositions only: an honest empty result instead of the whole catalog.
		in.addPart(Part{Type: PartText, Label: strings.TrimSpace(text), apply: func(plan *Plan) { plan.Nothing = true }}, in.tokens)
	}

	result := &Interpretation{Parts: in.parts, dropped: -1}
	in.describe(result)
	return result, nil
}

func (in *interpreter) has(kinds ...string) bool {
	return slices.ContainsFunc(in.parts, func(part Part) bool { return slices.Contains(kinds, part.Type) })
}

func (in *interpreter) discard(kind string) {
	for index := len(in.parts) - 1; index >= 0; index-- {
		if in.parts[index].Type == kind {
			in.discardAt(index)
		}
	}
}

func (in *interpreter) discardAt(index int) {
	in.parts = slices.Delete(in.parts, index, index+1)
	for _, t := range in.tokens {
		if t.part == index {
			t.part, t.ignored = -1, true
		} else if t.part > index {
			t.part--
		}
	}
}

func (in *interpreter) free() []*token {
	var result []*token
	for _, t := range in.tokens {
		if t.part < 0 && !t.ignored && !isStopWord(t.word) {
			result = append(result, t)
		}
	}
	// "то" is a stop word for PostgreSQL but not here; a query of stop words only stays searchable.
	if len(result) == 0 && len(in.parts) == 0 {
		return in.tokens
	}
	return result
}

// match takes the longest phrases first.
func (in *interpreter) match(kinds []string, minLength, maxLength int) {
	for length := maxLength; length >= minLength; length-- {
		// "поменять масло в двигателе": of two phrases of the same length "масло двигатель" says more.
		for weakAllowed := range length + 1 {
			in.matchLength(kinds, length, weakAllowed)
		}
	}
}

func (in *interpreter) matchLength(kinds []string, length, weakAllowed int) {
	for start := 0; ; start++ {
		free := in.free()
		if start+length > len(free) {
			break
		}
		window := free[start : start+length]
		stems := make([]string, length)
		weakCount := 0
		for index, t := range window {
			stems[index] = t.stem()
			if _, weak := in.weak[stems[index]]; weak {
				weakCount++
			}
		}
		if weakCount != weakAllowed {
			continue
		}
		key := phraseKey(stems)
		for _, kind := range kinds {
			if found := in.phrases[kind][key]; found != nil {
				in.take(found, window)
				start--
				break
			}
		}
	}
}

func (in *interpreter) take(found *meaning, window []*token) {
	words := make([]string, len(window))
	for index, t := range window {
		words[index] = t.resolved
	}
	part := Part{Type: found.kind, Value: found.value, Label: in.rawText(window)}
	switch found.kind {
	case PartWork, PartMake:
		group := tagGroup(found.tags, words)
		labels := make([]string, 0, len(found.tags))
		for _, tag := range found.tags {
			part.Slugs = append(part.Slugs, tag.Slug)
			labels = append(labels, tag.NameRU)
			if len(found.tags) > 1 {
				part.Options = append(part.Options, Option{Slug: tag.Slug, Label: tag.NameRU, Query: in.replace(window, tag.NameRU)})
			}
		}
		if len(labels) == 1 {
			part.Label = labels[0]
		}
		if found.kind == PartWork {
			part.apply = func(plan *Plan) { plan.Works = append(plan.Works, group) }
		} else {
			part.apply = func(plan *Plan) { plan.Makes = append(plan.Makes, group) }
		}
	case PartArea:
		group := AreaGroup{}
		mentions := []string{phraseQuery(words)}
		for _, area := range found.areas {
			part.Slugs = append(part.Slugs, area.Slug)
			group.Areas = append(group.Areas, RadiusFilter{Latitude: area.Latitude, Longitude: area.Longitude, RadiusMeters: area.RadiusMeters})
			mentions = append(mentions, phraseQuery(strings.Fields(textmatch.Normalize(area.Name))))
		}
		if len(found.areas) == 1 {
			part.Label = found.areas[0].NameRU
		}
		group.Mention = anyQuery(mentions)
		part.apply = func(plan *Plan) { plan.Areas = append(plan.Areas, group) }
	case PartCategory:
		part.apply = func(plan *Plan) { plan.Categories = append(plan.Categories, found.value) }
	case PartHours:
		part.apply = func(plan *Plan) { plan.Hours = append(plan.Hours, found.value) }
	case PartToday:
		part.apply = func(plan *Plan) { plan.Today = true }
	case PartCheap:
		part.apply = func(plan *Plan) { plan.Cheap = true }
	case PartNear:
		part.apply = func(plan *Plan) { plan.Near = true }
	}
	in.addPart(part, window)
}

func (in *interpreter) addPart(part Part, window []*token) {
	// The same thing said twice is one condition: "bmw бмв".
	for index, existing := range in.parts {
		if existing.Type == part.Type && part.Type != PartText && part.Type != PartAddress &&
			existing.Value == part.Value && slices.Equal(existing.Slugs, part.Slugs) {
			for _, t := range window {
				t.part = index
			}
			return
		}
	}
	in.parts = append(in.parts, part)
	for _, t := range window {
		t.part = len(in.parts) - 1
	}
}

// matchRest handles the words that are not in the dictionary: streets, names and everything else.
func (in *interpreter) matchRest() {
	var address, text, weak []*token
	afterMake, afterAddress := false, false
	for _, t := range in.tokens {
		if t.part >= 0 {
			afterMake = in.parts[t.part].Type == PartMake
			afterAddress = false
			continue
		}
		if t.ignored || isStopWord(t.word) {
			continue
		}
		_, isWeak := in.weak[t.stem()]
		numeric := textmatch.HasDigit(t.word)
		switch {
		case isWeak:
			weak = append(weak, t)
		case numeric && afterAddress:
			address = append(address, t)
		case numeric && afterMake:
			t.ignored = true // a model or a year: "bmw 320", "audi a4 2016"
		case t.presence.Address && !t.presence.Name:
			address = append(address, t)
			afterMake, afterAddress = false, true
		default:
			text = append(text, t)
			afterMake, afterAddress = false, false
		}
	}
	if len(in.parts) == 0 && len(address) == 0 && len(text) == 0 && len(weak) > 0 {
		if slices.ContainsFunc(weak, func(t *token) bool { _, ok := in.repair[t.stem()]; return ok }) {
			in.take(&meaning{kind: PartCategory, value: "car_repair"}, weak)
			return
		}
		text, weak = weak, nil
	}
	for _, t := range weak {
		t.ignored = true
	}
	in.addWords(PartAddress, address)
	in.addWords(PartText, text)
}

func (in *interpreter) addWords(kind string, tokens []*token) {
	if len(tokens) == 0 {
		return
	}
	queries := make([]string, len(tokens))
	for index, t := range tokens {
		queries[index] = wordQuery(t.resolved)
	}
	in.addPart(Part{Type: kind, Label: in.rawText(tokens), apply: func(plan *Plan) {
		plan.Words = append(plan.Words, queries...)
	}}, tokens)
}

func (in *interpreter) rawText(tokens []*token) string {
	words := make([]string, len(tokens))
	for index, t := range tokens {
		words[index] = t.raw
	}
	return strings.Join(words, " ")
}

// replace writes the query again with other words in place of the given ones. A preposition
// before a removed word goes with it.
func (in *interpreter) replace(removed []*token, replacement string) string {
	var words []string
	inserted := replacement == ""
	for index, t := range in.tokens {
		if slices.Contains(removed, t) {
			if !inserted {
				words = append(words, replacement)
				inserted = true
			}
			continue
		}
		if replacement == "" && isStopWord(t.word) && index+1 < len(in.tokens) && slices.Contains(removed, in.tokens[index+1]) {
			continue
		}
		words = append(words, t.raw)
	}
	for len(words) > 0 && replacement == "" && isStopWord(textmatch.Normalize(words[0])) {
		words = words[1:]
	}
	return strings.Join(words, " ")
}

func (in *interpreter) describe(result *Interpretation) {
	corrected := false
	words := make([]string, len(in.tokens))
	for index, t := range in.tokens {
		words[index] = t.resolved
		if t.resolved != t.word {
			corrected = true
		}
		// Weak words are not reported: nobody expects "замена" to be a condition.
		if _, weak := in.weak[t.stem()]; t.ignored && !weak && t.part < 0 {
			result.Ignored = append(result.Ignored, t.raw)
		}
	}
	full := strings.Join(words, " ")
	if corrected {
		result.Corrected = full
	}
	if utf8.RuneCountInString(full) >= 3 {
		result.name = full
	}
	for index := range result.Parts {
		var used []*token
		for _, t := range in.tokens {
			if t.part == index {
				used = append(used, t)
			}
		}
		result.Parts[index].Text = in.rawText(used)
		result.Parts[index].QueryWithout = in.replace(used, "")
	}
}

func tagGroup(tags []*dictionary.Tag, typed []string) TagGroup {
	group := TagGroup{}
	var phrases []string
	for _, tag := range tags {
		group.TagIDs = append(group.TagIDs, tag.ID)
		if tag.ServiceCategory != "" {
			group.Categories = append(group.Categories, tag.ServiceCategory)
		}
		phrases = append(phrases, phraseQuery(strings.Fields(textmatch.Normalize(tag.NameRU))))
		// Single words are too broad: an offer called "Мойка кузова" is not body repair.
		for _, alias := range tag.Aliases {
			if words := strings.Fields(textmatch.Normalize(alias.Alias)); len(words) > 1 {
				phrases = append(phrases, phraseQuery(words))
			}
		}
	}
	group.Offer = anyQuery(phrases)
	// All typed words in any order: "Сезонная замена шин, балансировка и хранение" mentions "хранение шин".
	if len(typed) > 0 {
		phrases = append(phrases, "("+strings.Join(typed, " & ")+")")
	}
	group.Mention = anyQuery(phrases)
	return group
}

// The queries below are built from normalized words only: letters and digits, nothing that
// to_tsquery could read as an operator.

func phraseQuery(words []string) string {
	return "(" + strings.Join(words, " <-> ") + ")"
}

func anyQuery(queries []string) string {
	unique := slices.Clone(queries)
	slices.Sort(unique)
	return strings.Join(slices.Compact(unique), " | ")
}

func wordQuery(word string) string {
	if utf8.RuneCountInString(word) < 3 || textmatch.HasDigit(word) {
		return word
	}
	return word + ":*"
}

// plan builds the search conditions, leaving out the dropped part.
func (i *Interpretation) plan() Plan {
	plan := Plan{Name: i.name}
	for index, part := range i.Parts {
		if index != i.dropped {
			part.apply(&plan)
		}
	}
	if i.OpenToday {
		plan.Hours = append(plan.Hours, HoursToday)
	}
	return plan
}

// relaxable lists the parts to drop when nothing matches, the least important first. What remains
// must still say what the person is looking for.
func (i *Interpretation) relaxable() []int {
	count := func(kinds ...string) int {
		total := 0
		for _, part := range i.Parts {
			if slices.Contains(kinds, part.Type) {
				total++
			}
		}
		return total
	}
	subjects := count(PartWork, PartMake, PartArea, PartAddress, PartCategory, PartText)
	var result []int
	for _, kind := range []string{PartToday, PartHours, PartText, PartAddress, PartArea, PartMake, PartWork} {
		for index := len(i.Parts) - 1; index >= 0; index-- {
			if i.Parts[index].Type != kind {
				continue
			}
			if subjects < 1 || subjects < 2 && kind != PartToday && kind != PartHours {
				continue
			}
			// Every service of a district is not an answer to "ремонт турбины мокотув".
			if kind == PartWork && count(PartWork, PartMake) < 2 {
				continue
			}
			result = append(result, index)
		}
	}
	return result
}

type relaxation struct {
	index     int
	openToday bool
}

// relaxations are the ways to get results, tried in order. Most services do not show their free
// time, so without it those that are open today are still the best answer to "сегодня".
func (i *Interpretation) relaxations() []relaxation {
	var result []relaxation
	for _, index := range i.relaxable() {
		if i.Parts[index].Type == PartToday {
			result = append(result, relaxation{index: index, openToday: true})
		}
		result = append(result, relaxation{index: index})
	}
	return result
}
