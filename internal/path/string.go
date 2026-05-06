package path

import "strings"

var replacements = map[string]string{
	"":  " ", // long space
	"\\": "-",
	"|":  "-",
	":":  "-",
	"?":  "",
	"<":  "(",
	">":  ")",
	"*":  "",
	"\"": "'",
}

var replacer *strings.Replacer

func Replacer() *strings.Replacer {
	if replacer == nil {
		oldnew := make([]string, 0, 2*len(replacements))
		for k, v := range replacements {
			oldnew = append(oldnew, k, v)
		}
		replacer = strings.NewReplacer(oldnew...)
	}

	return replacer
}

func sanitizeString(s string) string {
	sanitized := Replacer().Replace(s)
	return strings.Trim(sanitized, ". -")
}
