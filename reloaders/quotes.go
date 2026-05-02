package reloaders

import "strings"

func Quotes(text string) string {
	words := strings.Split(text, "\"")

	for i := range words {
		if i%2 == 1 {
			words[i] = strings.TrimSpace(words[i])
		}
	}
	result := strings.Join(words, "\"")
	word := strings.Split(result, "'")

	for i := range word {
		if i%2 == 1 {
			word[i] = strings.TrimSpace(word[i])
		}
	}
	return strings.Join(word, "'")
}
