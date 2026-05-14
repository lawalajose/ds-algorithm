package hexbin

import (
	"strconv"
	"strings"
)

// convertAnnotations scans s for (hex) and (bin) tokens and replaces
// each token together with the word immediately before it with the
// decimal representation of that word parsed in base 16 or 2.
// Words are defined as whitespace-separated tokens.
// If the word before the annotation is not a valid number in the
// given base, both the word and the annotation are left unchanged.

var numberVariables = []struct {
	name string
	base int
}{
	{"(hex)", 16},
	{"(bin)", 2},
}

func convertAnnotations(sentence string) string {
	newSlice := strings.Fields(sentence)

	for _, nv := range numberVariables {

		for i := 0; i < len(newSlice); i++ {
			if i > 0 && newSlice[i] == nv.name {

				number, err := strconv.ParseInt(newSlice[i-1], nv.base, 64)
				if err != nil {
					return sentence
				}
				num := strconv.Itoa(int(number))

				newSlice[i-1] = num
				newSlice = append(newSlice[:i], newSlice[i+1:]...)

			}
		}

		sentence = strings.Join(newSlice, " ")
	}

	return sentence
}
