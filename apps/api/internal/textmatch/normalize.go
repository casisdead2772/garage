// Package textmatch holds the text rules shared by the dictionary and the search: normalization,
// word stems, keyboard layout, transliteration and the distance between misspelled words.
package textmatch

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Polish and other Latin letters lose their accents, Ukrainian letters are mapped to Russian ones.
const (
	foldFrom = "ёэіїєґўąćęłńóśźżàáâãäåāăčçďđèéêëēėěìíîïīįľĺňñòôõöøōőřŕšşșťţțùúûüūůűųýÿž"
	foldTo   = "ееииегуacelnoszzaaaaaaaaccddeeeeeeeiiiiiillnnooooooorrssstttuuuuuuuuyyz"
)

var folds = func() map[rune]rune {
	from, to := []rune(foldFrom), []rune(foldTo)
	if len(from) != len(to) {
		panic("textmatch: fold tables have different lengths")
	}
	result := make(map[rune]rune, len(from))
	for index, letter := range from {
		result[letter] = to[index]
	}
	return result
}()

// Normalize lowercases text, folds accents and "ё", and turns everything except Latin and Cyrillic
// letters and digits into single spaces.
func Normalize(value string) string {
	var builder strings.Builder
	space := false
	for _, letter := range norm.NFKC.String(value) {
		letter = unicode.ToLower(letter)
		if folded, ok := folds[letter]; ok {
			letter = folded
		}
		if !IsWordRune(letter) {
			space = true
			continue
		}
		if space && builder.Len() > 0 {
			builder.WriteByte(' ')
		}
		space = false
		builder.WriteRune(letter)
	}
	return builder.String()
}

// IsWordRune reports whether a normalized rune belongs to a word.
func IsWordRune(letter rune) bool {
	return letter >= '0' && letter <= '9' || letter >= 'a' && letter <= 'z' || letter >= 'а' && letter <= 'я'
}

func isCyrillic(word string) bool {
	for _, letter := range word {
		if letter >= 'а' && letter <= 'я' {
			return true
		}
	}
	return false
}

// HasDigit reports whether the word contains a digit.
func HasDigit(word string) bool {
	return strings.ContainsAny(word, "0123456789")
}

// Longest first, so that the whole ending is removed.
var endings = []string{
	"иями", "иях", "ями", "ами", "ией", "иям", "ием", "его", "ого", "ему", "ому", "ыми", "ими",
	"ая", "яя", "ое", "ее", "ие", "ые", "ой", "ей", "ий", "ый", "ую", "юю", "ою", "ею", "их", "ых", "им", "ым",
	"ом", "ем", "ам", "ям", "ах", "ях", "ов", "ев", "ию", "ью", "ия", "ья", "ии",
	"и", "ы", "а", "я", "о", "е", "у", "ю", "ь", "й",
}

const minStemLength = 3

// Stem removes a Russian ending. Both sides of a comparison go through it, so it only has to be
// consistent, not linguistically exact. Latin words are returned unchanged.
func Stem(word string) string {
	if !isCyrillic(word) {
		return word
	}
	letters := []rune(word)
	for _, ending := range endings {
		if length := len(letters) - len([]rune(ending)); length >= minStemLength && strings.HasSuffix(word, ending) {
			letters = letters[:length]
			break
		}
	}
	// "мокотова" and "мокотов", "кузова" and "кузов": the second form has already lost its "ов".
	if count := len(letters); count >= minStemLength+2 && letters[count-1] == 'в' && (letters[count-2] == 'о' || letters[count-2] == 'е') {
		letters = letters[:count-2]
	}
	// A vowel that appears only in some forms: "колодок" and "колодки", "масел" and "масло".
	if count := len(letters); count > minStemLength+1 {
		last, vowel, before := letters[count-1], letters[count-2], letters[count-3]
		if strings.ContainsRune("клцн", last) && (vowel == 'о' || vowel == 'е') && !isVowel(before) {
			letters = append(append([]rune(nil), letters[:count-2]...), last)
		}
	}
	return string(letters)
}

func isVowel(letter rune) bool {
	return strings.ContainsRune("аеиоуыюяaeiouy", letter)
}
