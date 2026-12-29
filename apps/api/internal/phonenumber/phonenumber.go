// Package phonenumber holds the only rule for phone numbers typed by people.
package phonenumber

import (
	"errors"
	"regexp"
	"strings"
)

// maxInputLength bounds what is worth cleaning; E.164 itself has 15 digits.
const maxInputLength = 64

// ErrInvalid means that the text is not a number in international format.
var ErrInvalid = errors.New("phone is not E.164")

var (
	pattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
	noise   = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "")
)

// Normalize turns "+48 22 123-45-67" or "0048221234567" into E.164. A national
// number is refused: guessing its country could send a code to a stranger.
func Normalize(raw string) (string, error) {
	if len([]rune(raw)) > maxInputLength {
		return "", ErrInvalid
	}
	value := noise.Replace(strings.TrimSpace(raw))
	if strings.HasPrefix(value, "00") {
		value = "+" + value[2:]
	}
	if !pattern.MatchString(value) {
		return "", ErrInvalid
	}
	return value, nil
}
