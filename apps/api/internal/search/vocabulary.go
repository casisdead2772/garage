package search

import (
	"math"
	"slices"
	"strings"

	"pasat/apps/api/internal/dictionary"
	"pasat/apps/api/internal/textmatch"
)

// Types of a recognised part of the query.
const (
	PartWork     = "work"
	PartMake     = "make"
	PartArea     = "area"
	PartAddress  = "address"
	PartCategory = "category"
	PartText     = "text"
	PartPhone    = "phone"
	PartHours    = "hours"
	PartToday    = "today" // free time today, not only open doors
	PartCheap    = "cheap"
	PartNear     = "near"
)

// Conditions and kinds of services are fixed in code because each of them has its own SQL.
// Works and makes come from the dictionary.
var conditionPhrases = []struct {
	kind, value string
	phrases     []string
}{
	{PartHours, HoursNow, []string{"открыто сейчас", "открыт сейчас", "открытые сейчас", "работает сейчас", "работают сейчас", "сейчас", "открыто", "открыт", "открытый", "open now"}},
	{PartHours, HoursToday, []string{"открыто сегодня", "открыт сегодня", "работает сегодня", "работают сегодня"}},
	{PartToday, "", []string{"сегодня", "свободно сегодня", "свободное время сегодня", "есть время сегодня", "сегодня вечером", "сегодня утром", "сегодня днем"}},
	{PartHours, HoursTomorrow, []string{"завтра", "открыто завтра", "работает завтра"}},
	{PartHours, HoursSaturday, []string{"суббота", "субботу", "работает в субботу", "открыто в субботу"}},
	{PartHours, HoursSunday, []string{"воскресенье", "работает в воскресенье", "открыто в воскресенье"}},
	{PartHours, HoursWeekend, []string{"выходные", "выходной", "работает в выходные", "открыто в выходные"}},
	{PartHours, HoursNight, []string{"ночью", "ночь", "ночной", "работает ночью"}},
	{PartHours, HoursAlways, []string{"круглосуточно", "круглосуточный", "круглосуточная", "24 часа", "24 7", "24ч", "24h"}},
	{PartCheap, "", []string{"недорого", "недорогой", "недорогая", "дешево", "дешевый", "дешевле", "подешевле", "бюджетно", "бюджетный", "эконом", "cheap"}},
	{PartNear, "", []string{"рядом", "рядом со мной", "возле меня", "около меня", "поблизости", "ближайший", "ближайшая", "близко", "недалеко", "near me", "nearby"}},
}

var categoryPhrases = map[string][]string{
	"car_repair":    {"автосервис", "сто", "станция техобслуживания", "мастерская", "автомастерская", "автотехцентр", "техцентр", "сервисный центр", "автомеханик", "механик", "ремонт авто", "ремонт машины", "ремонт автомобиля", "car service"},
	"car_detailing": {"детейлинг", "детейлинг центр", "детейлинг студия", "detailing"},
}

// Words that say nothing about the kind of work on their own: "замена" alone must not find every
// service that replaces anything.
var weakWords = strings.Fields(`
	замена заменить поменять менять смена сменить ремонт ремонтировать отремонтировать починить починка чинить
	сделать делать установка установить поставить снять проверка проверить услуга сервис service
	авто автомобиль машина машинка тачка автомобильный цена стоимость прайс сколько стоит стоить
	передний задний левый правый верхний нижний полный частичный хороший лучший качественный нормальный проверенный
	срочно срочный быстро быстрый запись записаться мастер город год новый старый свой мой ищу найти нужен нужно
	надо хочу посоветуйте подскажите работа специалист адрес телефон тел
`)

// A bare "ремонт" or "сервис" still says that a repair shop is wanted.
var repairWords = strings.Fields(`ремонт ремонтировать отремонтировать починить починка чинить сервис service`)

var stopWords = func() map[string]struct{} {
	result := make(map[string]struct{})
	for _, word := range strings.Fields(`
		в во на для с со и или а по из за у к ко от до о об не мне мой нам где как что кто можно ли бы же это под при
		пожалуйста ул улица улице пр проспект проспекте al ul aleja aleje the for in of and
	`) {
		result[word] = struct{}{}
	}
	return result
}()

func isStopWord(word string) bool {
	_, ok := stopWords[word]
	return ok
}

// meaning is what a phrase stands for. Several tags or areas make it ambiguous.
type meaning struct {
	kind  string
	value string
	tags  []*dictionary.Tag
	areas []*dictionary.Area
}

type vocabularyWord struct{ word, stem string }

// vocabulary is the dictionary snapshot prepared for matching.
type vocabulary struct {
	source    *dictionary.Snapshot
	phrases   map[string]map[string]*meaning // by part type and phrase key
	maxLength int
	stems     map[string]struct{}
	words     []vocabularyWord
	weak      map[string]struct{}
	repair    map[string]struct{}
	symptoms  []preparedSymptom
	context   map[string]struct{} // stems of symptomContext
}

// phraseKey ignores the order of words and their endings.
func phraseKey(stems []string) string {
	sorted := slices.Clone(stems)
	slices.Sort(sorted)
	return strings.Join(sorted, " ")
}

func contentWords(normalized string) []string {
	words := strings.Fields(normalized)
	content := slices.DeleteFunc(slices.Clone(words), isStopWord)
	if len(content) == 0 {
		return words
	}
	return content
}

func stemsOf(words []string) []string {
	stems := make([]string, len(words))
	for index, word := range words {
		stems[index] = textmatch.Stem(word)
	}
	return stems
}

func tagPhrases(tag *dictionary.Tag) []string {
	phrases := []string{textmatch.Normalize(tag.NameRU), textmatch.Normalize(tag.Slug)}
	for _, alias := range tag.Aliases {
		phrases = append(phrases, textmatch.Normalize(alias.Alias))
	}
	return phrases
}

func newVocabulary(snapshot *dictionary.Snapshot) *vocabulary {
	v := &vocabulary{
		source:  snapshot,
		phrases: make(map[string]map[string]*meaning),
		stems:   make(map[string]struct{}),
		weak:    make(map[string]struct{}),
		repair:  make(map[string]struct{}),
		context: make(map[string]struct{}),
	}
	// The order matters: of two equally close corrections the earlier word wins.
	for _, tag := range snapshot.Works {
		for _, phrase := range tagPhrases(tag) {
			if m := v.add(PartWork, phrase); m != nil && !slices.Contains(m.tags, tag) {
				m.tags = append(m.tags, tag)
			}
		}
	}
	for _, tag := range snapshot.Makes {
		for _, phrase := range tagPhrases(tag) {
			if m := v.add(PartMake, phrase); m != nil && !slices.Contains(m.tags, tag) {
				m.tags = append(m.tags, tag)
			}
		}
	}
	for _, area := range snapshot.Areas {
		for _, name := range append([]string{area.NameRU, area.Name}, area.Aliases...) {
			if m := v.add(PartArea, textmatch.Normalize(name)); m != nil && !slices.Contains(m.areas, area) {
				m.areas = append(m.areas, area)
			}
		}
	}
	for _, condition := range conditionPhrases {
		for _, phrase := range condition.phrases {
			if m := v.add(condition.kind, textmatch.Normalize(phrase)); m != nil {
				m.value = condition.value
			}
		}
	}
	for category, phrases := range categoryPhrases {
		for _, phrase := range phrases {
			if m := v.add(PartCategory, textmatch.Normalize(phrase)); m != nil {
				m.value = category
			}
		}
	}
	v.addSymptoms(snapshot.Works)
	for _, word := range weakWords {
		word = textmatch.Normalize(word)
		v.addWord(word)
		v.weak[textmatch.Stem(word)] = struct{}{}
	}
	for _, word := range repairWords {
		v.repair[textmatch.Stem(textmatch.Normalize(word))] = struct{}{}
	}
	return v
}

func (v *vocabulary) add(kind, phrase string) *meaning {
	words := contentWords(phrase)
	if len(words) == 0 {
		return nil
	}
	for _, word := range words {
		v.addWord(word)
	}
	v.maxLength = max(v.maxLength, len(words))
	if v.phrases[kind] == nil {
		v.phrases[kind] = make(map[string]*meaning)
	}
	key := phraseKey(stemsOf(words))
	if v.phrases[kind][key] == nil {
		v.phrases[kind][key] = &meaning{kind: kind}
	}
	return v.phrases[kind][key]
}

func (v *vocabulary) addWord(word string) {
	stem := textmatch.Stem(word)
	if _, ok := v.stems[stem]; ok && slices.ContainsFunc(v.words, func(known vocabularyWord) bool { return known.word == word }) {
		return
	}
	v.stems[stem] = struct{}{}
	v.words = append(v.words, vocabularyWord{word: word, stem: stem})
}

func (v *vocabulary) knows(word string) bool {
	if isStopWord(word) {
		return true
	}
	_, ok := v.stems[textmatch.Stem(word)]
	return ok
}

// closest corrects a typing mistake, or returns an empty string.
func (v *vocabulary) closest(word string) (string, float64) {
	allowed := textmatch.AllowedDistance(word)
	if allowed == 0 || textmatch.HasDigit(word) {
		return "", 0
	}
	length := len([]rune(word))
	stem := textmatch.Stem(word)
	best, bestDistance := "", math.Inf(1)
	for _, known := range v.words {
		if knownLength := len([]rune(known.word)); knownLength < 4 || knownLength > length+3 || knownLength < length-3 {
			continue
		}
		distance := textmatch.Distance(word, known.word)
		if distance > allowed {
			distance = math.Inf(1)
		}
		if stemDistance := textmatch.Distance(stem, known.stem); stemDistance <= textmatch.AllowedDistance(stem) {
			distance = min(distance, stemDistance)
		}
		if distance < bestDistance {
			best, bestDistance = known.word, distance
		}
	}
	return best, bestDistance
}
