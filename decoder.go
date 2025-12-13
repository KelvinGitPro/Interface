package main

import (
	
	"regexp"
	"strconv"
	"strings"
	
)

// --------- Decoder (server-side logic) ----------
// decodeString expands patterns like [5 #] -> #####
func decodeString(s string) (string, error) {
	// Replace unicode minus sign if present
	s = strings.ReplaceAll(s, "−", "-")

	re := regexp.MustCompile(`\[(\d+)\s([^\]]+)\]`)
	matches := re.FindAllStringSubmatchIndex(s, -1)

	if len(matches) == 0 {
		// If there is at least one bracket but regex didn't match properly -> malformed
		if strings.Contains(s, "[") || strings.Contains(s, "]") {
			return "", errMalformed()
		}
		// No patterns, just return the original string
		return s, nil
	}

	var out strings.Builder
	last := 0
	for _, m := range matches {
		start, end := m[0], m[1]
		numS, numE := m[2], m[3]
		strS, strE := m[4], m[5]
		// append prefix
		out.WriteString(s[last:start])

		numStr := s[numS:numE]
		repStr := s[strS:strE]

		n, err := strconv.Atoi(numStr)
		if err != nil {
			return "", errMalformed()
		}
		if n < 0 || repStr == "" {
			return "", errMalformed()
		}

		out.WriteString(strings.Repeat(repStr, n))
		last = end
	}
	out.WriteString(s[last:])

	// If result still contains square brackets, consider malformed
	if strings.Contains(out.String(), "[") || strings.Contains(out.String(), "]") {
		return "", errMalformed()
	}

	return out.String(), nil
}

func errMalformed() error {
	return &malformedError{}
}

type malformedError struct{}

func (m *malformedError) Error() string { return "malformed input" }
