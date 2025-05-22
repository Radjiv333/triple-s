package pkg

import "strings"

func IsLowerCase(s string) bool {
	return s == strings.ToLower(s)
}