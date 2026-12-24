package openinghours

import "fmt"

func formatMinute(value int) string {
	if value == 1440 {
		return "00:00"
	}
	return fmt.Sprintf("%02d:%02d", value/60, value%60)
}

// Canonical formats normalized rules without locale-dependent names. The
// compact 24/7 form is used only for seven full-day intervals.
func Canonical(rules []Rule) string {
	if isFullWeek(rules) {
		return "24/7"
	}
	labels := [7]string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"}
	result := ""
	for index, rule := range rules {
		if index > 0 {
			if rule.Weekday == rules[index-1].Weekday {
				result += ", "
			} else {
				result += "; "
			}
		}
		if index == 0 || rule.Weekday != rules[index-1].Weekday {
			result += labels[rule.Weekday] + ": "
		}
		if rule.IsClosed {
			result += "closed"
		} else if rule.OpensAt != nil && rule.ClosesAt != nil {
			result += *rule.OpensAt + "-" + *rule.ClosesAt
		}
	}
	return result
}

func Display(legacy string, rules []Rule) string {
	if len(rules) == 0 {
		return legacy
	}
	return Canonical(rules)
}

func isFullWeek(rules []Rule) bool {
	if len(rules) != 7 {
		return false
	}
	seen := [7]bool{}
	for _, rule := range rules {
		if rule.Weekday < 0 || rule.Weekday > 6 || seen[rule.Weekday] || rule.IsClosed ||
			rule.OpensAt == nil || rule.ClosesAt == nil || *rule.OpensAt != "00:00" || *rule.ClosesAt != "00:00" {
			return false
		}
		seen[rule.Weekday] = true
	}
	return true
}
