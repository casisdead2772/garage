package phonenumber

import "testing"

func TestNormalize(t *testing.T) {
	t.Parallel()
	valid := map[string]string{
		"+48501234567":       "+48501234567",
		"+48 501 234 567":    "+48501234567",
		"0048 501 234 567":   "+48501234567",
		" +1.202.555.01.23 ": "+12025550123",
	}
	for input, expected := range valid {
		actual, err := Normalize(input)
		if err != nil {
			t.Errorf("Normalize(%q) returned error: %v", input, err)
		} else if actual != expected {
			t.Errorf("Normalize(%q) = %q, want %q", input, actual, expected)
		}
	}
	for _, input := range []string{"", "501234567", "+012345678", "+48501abc", "+4850123456789012", "++48501234567"} {
		if _, err := Normalize(input); err == nil {
			t.Errorf("Normalize(%q) unexpectedly succeeded", input)
		}
	}
}
