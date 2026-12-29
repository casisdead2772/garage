package search

import "testing"

func TestLooksPersonal(t *testing.T) {
	for text, want := range map[string]bool{
		"+48 501 002 003":            true,
		"позвоните 501002003":        true,
		"WVWZZZ1JZXW000001":          true,
		"WVW ZZZ 1JZ XW000001":       true,
		"WA 12345":                   true,
		"замена масла WX1234A":       true,
		"1234 AB-7":                  true,
		"ВА 12345":                   true, // Cyrillic letters
		"name@example.com":           true,
		"замена масла":               false,
		"замена масла bmw 320":       false,
		"ремонт kia 2016":            false,
		"замена масла 5w30":          false,
		"ул. Пулавска 15":            false,
		"шиномонтаж 24/7":            false,
		"замена масла до 200 злотых": false,
	} {
		if actual := looksPersonal(text); actual != want {
			t.Errorf("looksPersonal(%q) = %v, want %v", text, actual, want)
		}
	}
}
