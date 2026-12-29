package textmatch

import "strings"

const (
	latinKeys    = "qwertyuiop[]asdfghjkl;'zxcvbnm,.`"
	cyrillicKeys = "йцукенгшщзхъфывапролджэячсмитьбюё"
)

var layout = func() map[rune]rune {
	latin, cyrillic := []rune(latinKeys), []rune(cyrillicKeys)
	result := make(map[rune]rune, 2*len(latin))
	for index := range latin {
		result[latin[index]] = cyrillic[index]
		result[cyrillic[index]] = latin[index]
	}
	return result
}()

// SwitchLayout reads raw text as if the other of the Russian and English keyboards had been on.
func SwitchLayout(raw string) string {
	return strings.Map(func(letter rune) rune {
		if other, ok := layout[letter]; ok {
			return other
		}
		return letter
	}, strings.ToLower(raw))
}

type spelling struct{ from, to string }

// Longer spellings come first.
var latinToCyrillic = []spelling{
	{"shch", "щ"}, {"sch", "щ"}, {"yo", "е"}, {"zh", "ж"}, {"kh", "х"}, {"ch", "ч"}, {"sh", "ш"}, {"ts", "ц"},
	{"yu", "ю"}, {"ju", "ю"}, {"ya", "я"}, {"ja", "я"}, {"ye", "е"},
	{"a", "а"}, {"b", "б"}, {"c", "к"}, {"d", "д"}, {"e", "е"}, {"f", "ф"}, {"g", "г"}, {"h", "х"}, {"i", "и"},
	{"j", "й"}, {"k", "к"}, {"l", "л"}, {"m", "м"}, {"n", "н"}, {"o", "о"}, {"p", "п"}, {"q", "к"}, {"r", "р"},
	{"s", "с"}, {"t", "т"}, {"u", "у"}, {"v", "в"}, {"w", "в"}, {"x", "кс"}, {"y", "ы"}, {"z", "з"},
}

// Names of Polish streets and services typed in Cyrillic. The result has no Polish accents,
// the same as normalized names.
var cyrillicToLatin = []spelling{
	{"ия", "ia"}, {"ию", "iu"}, {"щ", "szcz"}, {"ш", "sz"}, {"ч", "cz"}, {"ж", "z"}, {"х", "ch"}, {"ц", "c"}, {"ю", "ju"}, {"я", "ja"},
	{"а", "a"}, {"б", "b"}, {"в", "w"}, {"г", "g"}, {"д", "d"}, {"е", "e"}, {"з", "z"}, {"и", "i"}, {"й", "j"},
	{"к", "k"}, {"л", "l"}, {"м", "m"}, {"н", "n"}, {"о", "o"}, {"п", "p"}, {"р", "r"}, {"с", "s"}, {"т", "t"},
	{"у", "u"}, {"ф", "f"}, {"ы", "y"}, {"ь", ""}, {"ъ", ""},
}

func respell(word string, spellings []spelling) string {
	var builder strings.Builder
next:
	for len(word) > 0 {
		for _, spelling := range spellings {
			if strings.HasPrefix(word, spelling.from) {
				builder.WriteString(spelling.to)
				word = word[len(spelling.from):]
				continue next
			}
		}
		size := len(string([]rune(word)[:1]))
		builder.WriteString(word[:size])
		word = word[size:]
	}
	return builder.String()
}

// Transliterate rewrites a normalized word in the other alphabet by its sound.
func Transliterate(word string) string {
	if isCyrillic(word) {
		return respell(word, cyrillicToLatin)
	}
	return respell(word, latinToCyrillic)
}
