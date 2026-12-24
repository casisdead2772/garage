package textmatch

// Letters that are often confused because they sound alike.
var similar = func() map[[2]rune]struct{} {
	result := make(map[[2]rune]struct{})
	for _, pair := range []string{"ао", "еи", "ея", "ия", "ыи", "дт", "зс", "гк", "бп", "вф", "жш", "щш", "цс", "vw", "ck", "sz", "iy", "dt", "ao"} {
		letters := []rune(pair)
		result[[2]rune{letters[0], letters[1]}] = struct{}{}
		result[[2]rune{letters[1], letters[0]}] = struct{}{}
	}
	return result
}()

func replaceCost(a, b rune) float64 {
	if a == b {
		return 0
	}
	if _, ok := similar[[2]rune{a, b}]; ok {
		return 0.5
	}
	return 1
}

// Distance counts typing mistakes between two words: a missing, extra or wrong letter costs 1,
// a letter that sounds alike or is doubled 0.5, two swapped letters 0.75.
func Distance(first, second string) float64 {
	a, b := []rune(first), []rune(second)
	rows := make([][]float64, len(a)+1)
	for i := range rows {
		rows[i] = make([]float64, len(b)+1)
		rows[i][0] = float64(i)
	}
	for j := range rows[0] {
		rows[0][j] = float64(j)
	}
	gap := func(word []rune, index int) float64 {
		if index > 0 && word[index] == word[index-1] {
			return 0.5
		}
		return 1
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			best := min(
				rows[i-1][j]+gap(a, i-1),
				rows[i][j-1]+gap(b, j-1),
				rows[i-1][j-1]+replaceCost(a[i-1], b[j-1]),
			)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] && a[i-1] != a[i-2] {
				best = min(best, rows[i-2][j-2]+0.75)
			}
			rows[i][j] = best
		}
	}
	return rows[len(a)][len(b)]
}

// AllowedDistance is how many mistakes a word of this length may have. Short words get none:
// one letter turns them into another word.
func AllowedDistance(word string) float64 {
	switch length := len([]rune(word)); {
	case length <= 3:
		return 0
	case length == 4:
		return 0.75
	case length <= 6:
		return 1
	case length <= 9:
		return 1.5
	default:
		return 2
	}
}
