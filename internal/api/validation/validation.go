package validation

import "strings"

type FieldErrors map[string]string

func (e FieldErrors) Error() string {
	var b strings.Builder
	first := true
	for k, v := range e {
		if !first {
			_, _ = b.WriteString("; ")
		}
		first = false
		_, _ = b.WriteString(k + ": " + v)
	}
	return b.String()
}
