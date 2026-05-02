package reloaders

import "regexp"

func Punctuation(text string) string {
	reBefore := regexp.MustCompile(`\s+([,.?:;!])`)
	text = reBefore.ReplaceAllString(text, "$1")

	reAfter := regexp.MustCompile(`([,.?:;!])([a-zA-Z0-9])`)
	text = reAfter.ReplaceAllString(text, "$1 $2")

	reSpace := regexp.MustCompile(`\s{2,}`)
	text = reSpace.ReplaceAllString(text, " ")

	return text
}
