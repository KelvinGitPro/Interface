package main


import (
	
	"strconv"
	"strings"
	
)

// simple encoder for server-side (group identical consecutive run-length)

func encodeString(input string) string {
	if input == "" {
		return ""
	}
	var sb strings.Builder
	runes := []rune(input)
	n := len(runes)
	count := 1
	for i := 1; i <= n; i++ {
		if i < n && runes[i] == runes[i-1] {
			count++
		} else {
			if count > 1 {
				sb.WriteString("[" + strconv.Itoa(count) + " " + string(runes[i-1]) + "]")
			} else {
				sb.WriteString(string(runes[i-1]))
			}
			count = 1
		}
	}
	return sb.String()
}
