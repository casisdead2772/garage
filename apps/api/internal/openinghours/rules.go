// Package openinghours contains the shared structured opening-hours contract,
// validation, deterministic legacy formatting and PostgreSQL JSON projection.
package openinghours

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
)

var (
	ErrInvalidRule     = errors.New("invalid opening hours rule")
	ErrIncompleteWeek  = errors.New("opening hours must cover all seven weekdays")
	ErrOverlappingRule = errors.New("opening hours rules overlap")
)

// Rule uses local wall-clock time. A 00:00 closing time denotes midnight at
// the end of the day; 00:00-00:00 is a full 24-hour interval.
type Rule struct {
	Weekday  int     `json:"weekday"`
	IsClosed bool    `json:"is_closed"`
	OpensAt  *string `json:"opens_at"`
	ClosesAt *string `json:"closes_at"`
}

func DecodeRules(data []byte) ([]Rule, error) {
	rules := make([]Rule, 0)
	if err := json.Unmarshal(data, &rules); err != nil {
		return nil, fmt.Errorf("decode opening hours rules: %w", err)
	}
	return rules, nil
}

type interval struct {
	start int
	end   int
}

// NormalizeWeek validates and splits overnight intervals. Every weekday must
// have at least one open interval or a closed marker. Gaps between open
// intervals are closed time; a closed marker itself covers the entire day.
func NormalizeWeek(rules []Rule) ([]Rule, error) {
	if len(rules) == 0 {
		return nil, ErrInvalidRule
	}
	normalized := make([]Rule, 0, len(rules)+1)
	byWeekday := [7][]interval{}
	for _, rule := range rules {
		if rule.Weekday < 0 || rule.Weekday > 6 {
			return nil, ErrInvalidRule
		}
		if rule.IsClosed {
			if rule.OpensAt != nil || rule.ClosesAt != nil {
				return nil, ErrInvalidRule
			}
			byWeekday[rule.Weekday] = append(byWeekday[rule.Weekday], interval{start: 0, end: 1440})
			normalized = append(normalized, Rule{Weekday: rule.Weekday, IsClosed: true})
			continue
		}
		if rule.OpensAt == nil || rule.ClosesAt == nil {
			return nil, ErrInvalidRule
		}
		opens, err := parseMinute(*rule.OpensAt)
		if err != nil {
			return nil, ErrInvalidRule
		}
		closes, err := parseMinute(*rule.ClosesAt)
		if err != nil {
			return nil, ErrInvalidRule
		}
		switch {
		case opens == 0 && closes == 0:
			normalized = appendOpen(normalized, rule.Weekday, 0, 1440)
			byWeekday[rule.Weekday] = append(byWeekday[rule.Weekday], interval{start: 0, end: 1440})
		case closes == 0 || opens < closes:
			end := closes
			if end == 0 {
				end = 1440
			}
			normalized = appendOpen(normalized, rule.Weekday, opens, end)
			byWeekday[rule.Weekday] = append(byWeekday[rule.Weekday], interval{start: opens, end: end})
		case opens > closes:
			normalized = appendOpen(normalized, rule.Weekday, opens, 1440)
			normalized = appendOpen(normalized, (rule.Weekday+1)%7, 0, closes)
			byWeekday[rule.Weekday] = append(byWeekday[rule.Weekday], interval{start: opens, end: 1440})
			byWeekday[(rule.Weekday+1)%7] = append(byWeekday[(rule.Weekday+1)%7], interval{start: 0, end: closes})
		default:
			return nil, ErrInvalidRule
		}
	}

	for _, intervals := range byWeekday {
		if len(intervals) == 0 {
			return nil, ErrIncompleteWeek
		}
		sort.Slice(intervals, func(i, j int) bool {
			if intervals[i].start == intervals[j].start {
				return intervals[i].end < intervals[j].end
			}
			return intervals[i].start < intervals[j].start
		})
		end := -1
		for _, item := range intervals {
			if item.start < end {
				return nil, ErrOverlappingRule
			}
			if item.end > end {
				end = item.end
			}
		}
	}
	sortRules(normalized)
	return normalized, nil
}

func appendOpen(rules []Rule, weekday, opens, closes int) []Rule {
	opensAt := formatMinute(opens)
	closesAt := formatMinute(closes)
	return append(rules, Rule{Weekday: weekday, OpensAt: &opensAt, ClosesAt: &closesAt})
}

func parseMinute(value string) (int, error) {
	if len(value) != 5 || value[2] != ':' {
		return 0, ErrInvalidRule
	}
	hour, err := strconv.Atoi(value[:2])
	if err != nil || hour < 0 || hour > 23 {
		return 0, ErrInvalidRule
	}
	minute, err := strconv.Atoi(value[3:])
	if err != nil || minute < 0 || minute > 59 {
		return 0, ErrInvalidRule
	}
	return hour*60 + minute, nil
}

func sortRules(rules []Rule) {
	sort.SliceStable(rules, func(i, j int) bool {
		if rules[i].Weekday != rules[j].Weekday {
			return rules[i].Weekday < rules[j].Weekday
		}
		if rules[i].OpensAt == nil || rules[j].OpensAt == nil {
			return rules[i].OpensAt == nil && rules[j].OpensAt != nil
		}
		if *rules[i].OpensAt != *rules[j].OpensAt {
			return *rules[i].OpensAt < *rules[j].OpensAt
		}
		if rules[i].ClosesAt == nil || rules[j].ClosesAt == nil {
			return rules[i].ClosesAt == nil && rules[j].ClosesAt != nil
		}
		return *rules[i].ClosesAt < *rules[j].ClosesAt
	})
}
