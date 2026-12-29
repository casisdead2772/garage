package search

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"pasat/apps/api/internal/dictionary"
	"pasat/apps/api/internal/textmatch"
)

const queryTimeout = 5 * time.Second

var errInvalidCursor = errors.New("cursor is invalid or does not match the filters")

// Position is where a page ended, in the order of results.
type Position struct {
	Score          float64
	DistanceMeters float64
	ID             string
}

type Store interface {
	Lookup
	// Search returns a page and, when there are more results, the position of its last item.
	Search(ctx context.Context, query Query, plan Plan, at time.Time) (Page, *Position, error)
	// Bookable returns the best matches that take bookings for a time or a day. It ignores the cursor
	// and the services already known to be free.
	Bookable(ctx context.Context, query Query, plan Plan, at time.Time, limit int) ([]Candidate, error)
	Count(ctx context.Context, query Query, plan Plan, at time.Time) (int, error)
	SuggestServices(ctx context.Context, words []string, limit int) ([]ServiceSuggestion, error)
	SuggestStreets(ctx context.Context, words []string, limit int) ([]StreetSuggestion, error)
	RecordSearch(ctx context.Context, properties map[string]any) error
}

type Dictionary interface {
	Snapshot(ctx context.Context) (*dictionary.Snapshot, error)
}

type Service struct {
	store      Store
	dictionary Dictionary
	now        func() time.Time
	freeTime   FreeTime  // nil when unknown
	freeOnDay  FreeOnDay // nil when unknown

	mu         sync.Mutex
	vocabulary *vocabulary
	recording  chan struct{}
}

func NewService(store Store, dictionary Dictionary) *Service {
	return &Service{store: store, dictionary: dictionary, now: time.Now, recording: make(chan struct{}, maxRecording)}
}

// SetClock replaces the clock in tests: "open now" depends on it.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// words returns the matching data of the current dictionary, built once per snapshot.
func (s *Service) words(ctx context.Context) (*vocabulary, error) {
	snapshot, err := s.dictionary.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.vocabulary == nil || s.vocabulary.source != snapshot {
		s.vocabulary = newVocabulary(snapshot)
	}
	return s.vocabulary, nil
}

func (s *Service) List(ctx context.Context, query Query) (Page, error) {
	filterHash, err := query.filterHash()
	if err != nil {
		return Page{}, err
	}
	query.FilterHash = filterHash
	query.Cursor, err = decodeCursor(query.RawCursor, filterHash)
	if err != nil {
		return Page{}, errInvalidCursor
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	interpretation := &Interpretation{dropped: -1}
	var carMake *dictionary.Tag
	if query.Text != "" || query.CarMake != "" {
		words, err := s.words(ctx)
		if err != nil {
			return Page{}, err
		}
		carMake = words.makeByName(query.CarMake)
		if query.Text != "" {
			if interpretation, err = words.Interpret(ctx, s.store, query.Text); err != nil {
				return Page{}, err
			}
		}
	}
	plan := func() Plan {
		plan := interpretation.plan()
		if carMake != nil {
			plan.CarMakeID = carMake.ID
		}
		return plan
	}

	at := s.now().Truncate(time.Second)
	if query.Cursor != nil {
		at = time.Unix(query.Cursor.At, 0)
		if query.Cursor.Dropped >= len(interpretation.Parts) {
			return Page{}, errInvalidCursor
		}
		interpretation.dropped, interpretation.OpenToday = query.Cursor.Dropped, query.Cursor.OpenToday
	}
	page, position, err := s.search(ctx, query, plan(), at)
	if err != nil {
		return Page{}, err
	}
	if page.Total == 0 && query.Cursor == nil {
		for _, step := range interpretation.relaxations() {
			interpretation.dropped, interpretation.OpenToday = step.index, step.openToday
			if page, position, err = s.search(ctx, query, plan(), at); err != nil {
				return Page{}, err
			}
			if page.Total > 0 {
				break
			}
			interpretation.dropped, interpretation.OpenToday = -1, false
		}
		if page.Total == 0 {
			if page.Limiting, err = s.limitingFilter(ctx, query, plan(), at); err != nil {
				return Page{}, err
			}
		}
	}

	if query.Text != "" {
		interpretation.NeedsLocation = query.Radius == nil &&
			slices.ContainsFunc(interpretation.Parts, func(part Part) bool { return part.Type == PartNear })
		page.Interpretation = interpretation
		if interpretation.dropped >= 0 {
			page.Relaxed = &interpretation.Parts[interpretation.dropped]
		}
	}
	if carMake != nil {
		page.CarMake = &MakeName{Slug: carMake.Slug, NameRU: carMake.NameRU}
	}
	if position != nil {
		encoded, err := EncodeCursor(Cursor{
			Version: CursorVersion, FilterHash: filterHash, At: at.Unix(), Dropped: interpretation.dropped,
			OpenToday: interpretation.OpenToday,
			Score:     position.Score, DistanceMeters: position.DistanceMeters, ID: position.ID,
		})
		if err != nil {
			return Page{}, err
		}
		page.NextCursor = &encoded
	}
	s.record(ctx, query, page)
	return page, nil
}

// limitingFilter finds the chosen filter that alone hides every result.
func (s *Service) limitingFilter(ctx context.Context, query Query, plan Plan, at time.Time) (*LimitingFilter, error) {
	for _, candidate := range []struct {
		parameter string
		set       bool
		clear     func(*Query)
	}{
		{"open_now", query.OpenNow, func(q *Query) { q.OpenNow = false }},
		{"free_on", query.FreeOn != "", func(q *Query) { q.FreeOn = "" }},
		{"bookable", query.Bookable, func(q *Query) { q.Bookable = false }},
		{"area", query.Area != nil, func(q *Query) { q.Area = nil }},
		{"radius", query.Radius != nil, func(q *Query) { q.Radius, q.Sort = nil, "" }},
		{"price_category", query.PriceCategory != "", func(q *Query) { q.PriceCategory = "" }},
		{"category", len(query.Categories) > 0, func(q *Query) { q.Categories = nil }},
		{"make", len(query.Makes) > 0, func(q *Query) { q.Makes = nil }},
		{"tag", len(query.Tags) > 0, func(q *Query) { q.Tags = nil }},
		{"has_website", query.HasWebsite, func(q *Query) { q.HasWebsite = false }},
		{"has_phone", query.HasPhone, func(q *Query) { q.HasPhone = false }},
		{"has_address", query.HasAddress, func(q *Query) { q.HasAddress = false }},
		{"exclude_duplicates", query.ExcludeDuplicates, func(q *Query) { q.ExcludeDuplicates = false }},
	} {
		if !candidate.set {
			continue
		}
		wider := query
		candidate.clear(&wider)
		total, err := s.count(ctx, wider, plan, at)
		if err != nil {
			return nil, err
		}
		if total > 0 {
			return &LimitingFilter{Parameter: candidate.parameter, Total: total}, nil
		}
	}
	return nil, nil
}

func (v *vocabulary) makeByName(name string) *dictionary.Tag {
	words := contentWords(textmatch.Normalize(name))
	if len(words) == 0 {
		return nil
	}
	if found := v.phrases[PartMake][phraseKey(stemsOf(words))]; found != nil {
		return found.tags[0]
	}
	// The garage accepts free text, so the model may be written into the make: "BMW 320".
	for length := len(words) - 1; length > 0; length-- {
		if found := v.phrases[PartMake][phraseKey(stemsOf(words[:length]))]; found != nil {
			return found.tags[0]
		}
	}
	return nil
}
