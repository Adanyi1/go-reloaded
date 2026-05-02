package reloaders

import (
	"strings"
	"unicode"
)

func startsWithVowelSound(word string) bool {
	w := strings.ToLower(word)

	if len(w) == 0 {
		return false
	}

	// silent "h"
	silentH := []string{"honest", "hour", "honor", "heir"}
	for _, h := range silentH {
		if strings.HasPrefix(w, h) {
			return true
		}
	}

	// "u" sounding like "you"
	hardU := []string{"uni", "use", "user", "ut"}
	for _, u := range hardU {
		if strings.HasPrefix(w, u) {
			return false
		}
	}

	// acronyms (MBA, FBI, etc.)
	if unicode.IsUpper(rune(word[0])) {
		if strings.ContainsRune("AEFHILMNORSX", rune(word[0])) {
			return true
		}
		return false
	}

	// normal vowels
	switch w[0] {
	case 'a', 'e', 'i', 'o', 'u':
		return true
	}

	return false
}

func Articles(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words)-1; i++ {
		current := words[i]
		next := words[i+1]

		useAn := startsWithVowelSound(next)

		if (current == "a" || current == "A") && useAn {
			if current == "A" {
				words[i] = "An"
			} else {
				words[i] = "an"
			}
		} else if (current == "an" || current == "An") && !useAn {
			if current == "An" {
				words[i] = "A"
			} else {
				words[i] = "a"
			}
		}
	}

	return strings.Join(words, " ")
}
