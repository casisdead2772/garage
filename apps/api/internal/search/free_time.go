package search

import (
	"cmp"
	"context"
	"slices"
	"time"
)

// FreeTime finds the first free time or day of services for a job of the given length. Zero
// minutes mean a job of any length. Services without free time are absent from the result.
type FreeTime func(ctx context.Context, pointIDs []string, minutes int) (map[string]NearestTime, error)

type NearestTime struct {
	StartsAt time.Time
	TimeZone string
}

// Candidate is a matching service that takes bookings for a time or a day.
type Candidate struct {
	ID string
	// Minutes is the length of the first matched offer, or zero.
	Minutes int
}

const (
	// maxTodayCandidates bounds "сегодня": only the best matches are checked for free time.
	maxTodayCandidates = 300
	// maxSoonPage is the longest page that is reordered by free time. Longer ones are for the map.
	maxSoonPage = 50
	// maxJobMinutes is the longest job looked up; a longer one is agreed with the service anyway.
	maxJobMinutes = 24 * 60
)

// WithFreeTime turns on "free today" and the ranking by free time.
func (s *Service) WithFreeTime(find FreeTime) *Service {
	s.freeTime = find
	return s
}

// nearest asks for the free time once per job length, and there are only a few different ones.
func (s *Service) nearest(ctx context.Context, candidates []Candidate) (map[string]NearestTime, error) {
	byMinutes := make(map[int][]string)
	for _, candidate := range candidates {
		minutes := min(candidate.Minutes, maxJobMinutes)
		byMinutes[minutes] = append(byMinutes[minutes], candidate.ID)
	}
	result := make(map[string]NearestTime, len(candidates))
	for minutes, ids := range byMinutes {
		found, err := s.freeTime(ctx, ids, minutes)
		if err != nil {
			return nil, err
		}
		for id, item := range found {
			result[id] = item
		}
	}
	return result, nil
}

// daysUntil counts local calendar days, so tonight and tomorrow morning are one day apart.
func (n NearestTime) daysUntil(at time.Time) int {
	zone, err := time.LoadLocation(n.TimeZone)
	if err != nil {
		zone = time.UTC
	}
	date := func(value time.Time) time.Time {
		year, month, day := value.In(zone).Date()
		return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	}
	return int(date(n.StartsAt).Sub(date(at)).Hours() / 24)
}

// withFreeToday resolves "сегодня" into the services that have free time today.
func (s *Service) withFreeToday(ctx context.Context, query Query, plan Plan, at time.Time) (Plan, error) {
	if !plan.Today {
		return plan, nil
	}
	plan.FreeIDs = []string{}
	if s.freeTime == nil {
		return plan, nil
	}
	candidates, err := s.store.Bookable(ctx, query, plan, at, maxTodayCandidates)
	if err != nil {
		return plan, err
	}
	nearest, err := s.nearest(ctx, candidates)
	if err != nil {
		return plan, err
	}
	for _, candidate := range candidates {
		if item, ok := nearest[candidate.ID]; ok && item.daysUntil(at) <= 0 {
			plan.FreeIDs = append(plan.FreeIDs, candidate.ID)
		}
	}
	return plan, nil
}

func (s *Service) search(ctx context.Context, query Query, plan Plan, at time.Time) (Page, *Position, error) {
	plan, err := s.withFreeToday(ctx, query, plan, at)
	if err != nil {
		return Page{}, nil, err
	}
	page, position, err := s.store.Search(ctx, query, plan, at)
	if err == nil {
		err = s.raiseSoon(ctx, page, query.Weights.Quality, at)
	}
	return page, position, err
}

func (s *Service) count(ctx context.Context, query Query, plan Plan, at time.Time) (int, error) {
	plan, err := s.withFreeToday(ctx, query, plan, at)
	if err != nil {
		return 0, err
	}
	return s.store.Count(ctx, query, plan, at)
}

// raiseSoon moves services with an early free time up within their page. Free time changes with
// every booking and is not known to the ranking query, so it must not decide which page a service
// is on: then the cursor would skip or repeat services. The cost is that a service with free time
// today does not come from a later page. It is a quality signal, so it only orders
// equally relevant services.
func (s *Service) raiseSoon(ctx context.Context, page Page, weights QualityWeights, at time.Time) error {
	if s.freeTime == nil || len(page.Items) < 2 || len(page.Items) > maxSoonPage {
		return nil
	}
	var candidates []Candidate
	for _, item := range page.Items {
		if item.takesTime() {
			candidate := Candidate{ID: item.ID}
			if len(item.MatchedOffers) > 0 {
				candidate.Minutes = item.MatchedOffers[0].DurationMinutes
			}
			candidates = append(candidates, candidate)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	nearest, err := s.nearest(ctx, candidates)
	if err != nil {
		return err
	}
	share := weights.Share(weights.FreeTime)
	for index := range page.Items {
		item := &page.Items[index]
		if free, ok := nearest[item.ID]; ok {
			item.Score += share / float64(1+max(0, free.daysUntil(at)))
		}
	}
	slices.SortStableFunc(page.Items, func(a, b Result) int { return cmp.Compare(b.Score, a.Score) })
	return nil
}

func (r Result) takesTime() bool {
	return r.DayBooking || r.OnlineBooking == "slots" || r.OnlineBooking == "both"
}
