package reloaders

import "strings"

func Processor(text string) string {
	words := strings.Split(text, "\n")
	for i := range words {
		words[i] = Casing(words[i])
		words[i] = Articles(words[i])
		words[i] = HexAndBin(words[i])
		words[i] = Quotes(words[i])
		words[i] = Punctuation(words[i])
	}
	return strings.Join(words, "\n")
}
