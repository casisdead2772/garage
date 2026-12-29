package search

import (
	"slices"
	"strings"

	"pasat/apps/api/internal/dictionary"
	"pasat/apps/api/internal/textmatch"
)

// symptom leads from what a driver notices to the work that finds the cause. It matches when the
// text has a word from every group, in any order. "не X" matches X only right after "не".
//
// The list is code and not aliases of works: an alias says "this is the name of the work" and is
// searched in the texts of services, while a symptom is a guess that has to be explained.
type symptom struct {
	cause  string // completes "Похоже на ..."
	works  []string
	groups [][]string
}

func anyOf(words string) []string {
	var result []string
	for _, word := range strings.Split(words, ",") {
		result = append(result, strings.TrimSpace(word))
	}
	return result
}

const (
	leakWords    = "течет, потек, потекло, течь, подтекает, капает, уходит, убывает, утечка"
	shakeWords   = "бьет, биение, вибрация, вибрирует, вибрации, трясет, трясется, дрожит"
	engineWords  = "двигатель, двигателя, двигателе, мотор, мотора, движок, движка"
	brakeWords   = "тормоз, тормоза, тормозов, тормозах, тормозит, тормозят, торможение, торможении, торможу, тормозить, тормозные, тормозная, колодки"
	noAnswer     = "не работает, не включается, не дует"
	jerkingWords = "дергается, дергает, пинается, пинает, толкается, рывки, рывками, буксует, пробуксовывает"
)

// symptoms are tried in order, so the more exact ones come first.
var symptoms = []symptom{
	{"износ тормозных дисков", []string{"brake-system-diagnostics"}, [][]string{anyOf(shakeWords), anyOf(brakeWords)}},
	{"износ тормозных колодок или дисков", []string{"brake-system-diagnostics"}, [][]string{anyOf("скрипит, скрипят, скрип, визжит, визжат, визг, свистит, свистят, скрежет, скрежещет"), anyOf(brakeWords)}},
	{"неисправность тормозной системы", []string{"brake-system-diagnostics"}, [][]string{anyOf("проваливается, провалилась, мягкая, ватная, тугая"), anyOf("педаль, " + brakeWords)}},
	{"неисправность тормозной системы", []string{"brake-system-diagnostics"}, [][]string{anyOf("не тормозит, не держит, плохо"), anyOf(brakeWords)}},
	{"износ сцепления", []string{"clutch-replacement"}, [][]string{anyOf(jerkingWords + ", не выжимается, ведет, пахнет"), anyOf("сцепление, сцепления, сцеплением")}},
	{"неисправность коробки передач", []string{"automatic-transmission-repair"}, [][]string{anyOf(jerkingWords + ", не переключается, не переключаются"), anyOf("акпп, коробка, автомат, передача, передачи")}},
	{"износ подвески", []string{"suspension-diagnostics"}, [][]string{anyOf("стучит, стучат, стук, стуки, гремит, грохот, скрипит, скрип"), anyOf("подвеска, подвеске, подвески, ходовая, ходовой, кочках, кочки, ямах, неровностях")}},
	{"износ шарнира привода", []string{"drive-shaft-repair", "suspension-diagnostics"}, [][]string{anyOf("хрустит, хруст, щелкает, щелчки"), anyOf("поворот, повороте, поворотах, шрус")}},
	{"неисправность рулевой рейки", []string{"steering-rack-repair", "suspension-diagnostics"}, [][]string{anyOf("люфт, люфтит, тугой, туго, тяжело, тяжелый"), anyOf("руль, руля, рулевое")}},
	{"нарушение баланса колёс", []string{"wheel-balancing", "tyre-fitting"}, [][]string{anyOf(shakeWords), anyOf("руль, руле, скорость, скорости, колесо")}},
	{"нарушение углов установки колёс", []string{"wheel-alignment"}, [][]string{anyOf("тянет, уводит, ведет, косит"), anyOf("сторону, вправо, влево, вбок, руль")}},
	{"износ ступичного подшипника", []string{"wheel-bearing-replacement", "suspension-diagnostics"}, [][]string{anyOf("гудит, гудят, гул, воет"), anyOf("колесо, колеса, подшипник, ступица, скорости")}},
	{"неисправность двигателя или датчиков", []string{"computer-diagnostics"}, [][]string{anyOf("горит, загорелся, загорелась, зажегся, мигает, моргает, выскочил, выскочила"), anyOf("чек, check, abs, абс, airbag")}},
	{"неисправность электрики или пуска двигателя", []string{"auto-electric", "computer-diagnostics"}, [][]string{anyOf("заводится, заводиться, завелась, завести, крутит, схватывает")}},
	{"утечку тока или неисправность генератора", []string{"auto-electric"}, [][]string{anyOf("садится, сел, разряжается, разрядился, разряжен"), anyOf("аккумулятор, акб, батарея")}},
	{"нехватку хладагента или неисправность кондиционера", []string{"car-air-conditioning", "ac-recharge"}, [][]string{anyOf("не холодит, не охлаждает, не морозит, " + noAnswer), anyOf("кондиционер, кондей, климат, автокондиционер")}},
	{"неисправность системы охлаждения и отопления", []string{"cooling-system-repair", "engine-diagnostics", "engine-repair"}, [][]string{anyOf("не греет, холодная, холодный, " + noAnswer), anyOf("печка, печку, отопитель")}},
	{"перегрев двигателя", []string{"cooling-system-repair", "engine-diagnostics", "engine-repair"}, [][]string{anyOf("греется, перегревается, перегрелся, перегрев, кипит, закипел, закипела"), anyOf(engineWords + ", машина, антифриз, тосол, радиатор")}},
	{"утечку охлаждающей жидкости", []string{"cooling-system-repair", "engine-diagnostics", "engine-repair"}, [][]string{anyOf(leakWords), anyOf("антифриз, тосол, радиатор, охлаждающая")}},
	{"утечку масла или износ двигателя", []string{"engine-diagnostics", "engine-repair"}, [][]string{anyOf(leakWords + ", жрет, ест"), anyOf("масло, масла")}},
	{"неисправность двигателя", []string{"engine-diagnostics", "engine-repair", "computer-diagnostics"}, [][]string{anyOf("стучит, стук, дымит, дымится"), anyOf(engineWords + ", машина")}},
	{"неисправность двигателя", []string{"engine-diagnostics", "engine-repair", "computer-diagnostics"}, [][]string{anyOf("дым"), anyOf("трубы, труба, выхлопной, белый, черный, синий, сизый, капота")}},
	{"сбои в работе двигателя", []string{"engine-diagnostics", "computer-diagnostics"}, [][]string{anyOf("троит, глохнет, заглохла, плавают, " + jerkingWords + ", не тянет"), anyOf(engineWords + ", машина, ходу, обороты, холостых")}},
	{"сбои в работе двигателя", []string{"engine-diagnostics", "computer-diagnostics"}, [][]string{anyOf("троит, глохнет")}},
	{"прогар выхлопной системы", []string{"exhaust-repair"}, [][]string{anyOf("рычит, прогорел, ревет, громкий, гремит"), anyOf("глушитель, выхлоп")}},
	{"износ приводного ремня", []string{"accessory-belt-replacement", "general-maintenance"}, [][]string{anyOf("свистит, свист, визжит, скрипит"), anyOf("ремень, капотом, капота")}},
}

// Circumstances that people add to a symptom. They do not change the answer.
var symptomContext = strings.Fields(`
	утром холодную горячую холодная холодном ходу езде едет ехать стоит скорости кочках руль руле начал начала
	стал стала постоянно иногда сильно немного очень когда если после зимой летом почему что-то странно
`)

type symptomGroup struct {
	stems   map[string]bool
	negated map[string]bool // match only after "не"
}

type preparedSymptom struct {
	cause  string
	tags   []*dictionary.Tag
	groups []symptomGroup
}

func (v *vocabulary) addSymptoms(works []*dictionary.Tag) {
	for _, item := range symptoms {
		prepared := preparedSymptom{cause: item.cause}
		for _, slug := range item.works {
			if index := slices.IndexFunc(works, func(tag *dictionary.Tag) bool { return tag.Slug == slug }); index >= 0 {
				prepared.tags = append(prepared.tags, works[index])
			}
		}
		if len(prepared.tags) == 0 {
			continue // The works were switched off.
		}
		for _, words := range item.groups {
			group := symptomGroup{stems: map[string]bool{}, negated: map[string]bool{}}
			for _, word := range words {
				word, negated := strings.CutPrefix(word, "не ")
				word = textmatch.Normalize(word)
				v.addWord(word)
				if negated {
					group.negated[textmatch.Stem(word)] = true
				} else {
					group.stems[textmatch.Stem(word)] = true
				}
			}
			prepared.groups = append(prepared.groups, group)
		}
		v.symptoms = append(v.symptoms, prepared)
	}
	for _, word := range symptomContext {
		word = textmatch.Normalize(word)
		v.addWord(word)
		v.context[textmatch.Stem(word)] = struct{}{}
	}
}

// matchSymptom takes the first symptom whose every group is present. It runs before the works,
// because the thing that fails is often a work by itself: "течет масло" is not an oil change.
func (in *interpreter) matchSymptom() {
	free := in.free()
	for _, item := range in.symptoms {
		var used []*token
		complete := true
		for _, group := range item.groups {
			found := false
			for _, t := range free {
				if stem := t.stem(); group.stems[stem] || group.negated[stem] && in.negated(t) {
					found = true
					if !slices.Contains(used, t) {
						used = append(used, t)
					}
				}
			}
			complete = complete && found
		}
		// One word cannot be both the sign and the thing.
		if !complete || len(used) < len(item.groups) {
			continue
		}
		slices.SortFunc(used, func(a, b *token) int { return a.start - b.start })
		in.takeSymptom(item, used)
		return
	}
}

func (in *interpreter) negated(t *token) bool {
	index := slices.Index(in.tokens, t)
	return index > 0 && in.tokens[index-1].resolved == "не"
}

func (in *interpreter) takeSymptom(item preparedSymptom, used []*token) {
	part := Part{Type: PartWork, LikelyCause: item.cause}
	labels := make([]string, 0, len(item.tags))
	for _, tag := range item.tags {
		part.Slugs = append(part.Slugs, tag.Slug)
		labels = append(labels, tag.NameRU)
	}
	part.Label = strings.Join(labels, ", ")
	// The typed words are not searched: a text with "масло" is no sign of engine diagnostics.
	group := tagGroup(item.tags, nil)
	part.apply = func(plan *Plan) { plan.Works = append(plan.Works, group) }
	in.addPart(part, used)
	for _, t := range in.free() {
		if _, ok := in.context[t.stem()]; ok {
			t.ignored = true
		}
	}
}

// dropGuess leaves the symptom out when the person also named a work.
func (in *interpreter) dropGuess() {
	guess := slices.IndexFunc(in.parts, func(part Part) bool { return part.LikelyCause != "" })
	if guess >= 0 && slices.ContainsFunc(in.parts, func(part Part) bool { return part.Type == PartWork && part.LikelyCause == "" }) {
		in.discardAt(guess)
	}
}
