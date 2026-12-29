package textmatch

import "testing"

func TestNormalize(t *testing.T) {
	for input, expected := range map[string]string{
		"  Замена МАСЛА!!! ":             "замена масла",
		"Сход-развал":                    "сход развал",
		"ул. Ёлочная, 7":                 "ул елочная 7",
		"Żółta Łódź":                     "zolta lodz",
		"Škoda / Citroën":                "skoda citroen",
		"Puławska":                       "pulawska",
		"...":                            "",
		"заміна оливи":                   "замина оливи",
		"и\u0306од e\u0301":              "йод e",
		"\uff22\uff2d\uff37 № 5\u00a0км": "bmw no 5 км",
	} {
		if actual := Normalize(input); actual != expected {
			t.Errorf("Normalize(%q) = %q, want %q", input, actual, expected)
		}
	}
}

func TestStemJoinsForms(t *testing.T) {
	for _, forms := range [][]string{
		{"колодки", "колодок", "колодкам", "колодка"},
		{"масло", "масла", "масел", "маслом"},
		{"замена", "замену", "замены", "замен"},
		{"шины", "шин", "шинами", "шину"},
		{"двигатель", "двигателя", "двигателей"},
		{"тойота", "тойоты", "тойоту"},
		{"мокотов", "мокотове", "мокотова"},
	} {
		for _, form := range forms[1:] {
			if Stem(form) != Stem(forms[0]) {
				t.Errorf("Stem(%q) = %q, Stem(%q) = %q", form, Stem(form), forms[0], Stem(forms[0]))
			}
		}
	}
}

func TestVariants(t *testing.T) {
	for raw, expected := range map[string]string{"vfckj": "масло", "ibyjvjynf;": "шиномонтаж", "иьц": "bmw", "RJKJLRB": "колодки"} {
		if actual := SwitchLayout(raw); actual != expected {
			t.Errorf("SwitchLayout(%q) = %q, want %q", raw, actual, expected)
		}
	}
	for word, expected := range map[string]string{"zamena": "замена", "shinomontazh": "шиномонтаж", "пулавска": "pulawska", "жолибож": "zoliboz"} {
		if actual := Transliterate(word); actual != expected {
			t.Errorf("Transliterate(%q) = %q, want %q", word, actual, expected)
		}
	}
}

func TestDistanceSeparatesMistakesFromOtherWords(t *testing.T) {
	for _, pair := range [][2]string{{"тармаза", "тормоза"}, {"шиномантаж", "шиномонтаж"}, {"масал", "масла"}, {"фольцваген", "фольксваген"}, {"кондицонер", "кондиционер"}} {
		if Distance(pair[0], pair[1]) > AllowedDistance(pair[0]) {
			t.Errorf("%q must be accepted as %q", pair[0], pair[1])
		}
	}
	for _, pair := range [][2]string{{"марка", "масло"}, {"кофе", "мойка"}, {"рыба", "рама"}, {"стол", "стук"}, {"bmw", "bmx"}} {
		if Distance(pair[0], pair[1]) <= AllowedDistance(pair[0]) {
			t.Errorf("%q must not be accepted as %q", pair[0], pair[1])
		}
	}
}
