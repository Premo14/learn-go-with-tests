package iteration

import "strings"

func Repeat(char string, n int) string {
	var repeated strings.Builder
	for i := 0; i < n; i++ {
		repeated.WriteString(char)
	}
	return repeated.String()
}

func main() {}
