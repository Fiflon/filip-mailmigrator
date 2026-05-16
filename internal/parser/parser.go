package parser

import (
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
)

var rfc822SizeRe = regexp.MustCompile(`RFC822\.SIZE\s+(\d+)`)

func ParseFetchSize(rawResponse string) (int64, error) {
	matches := rfc822SizeRe.FindStringSubmatch(rawResponse)
	if len(matches) < 2 {
		return 0, fmt.Errorf("parser: nie można sparsować RFC822.SIZE z: %q", rawResponse)
	}
	return strconv.ParseInt(matches[1], 10, 64)
}

func findLinesWithPrefix(rawResponse string, prefix string) []string {
	var result []string
	lines := strings.SplitSeq(rawResponse, "\n")

	for line := range lines {
		cleanLine := strings.TrimSpace(line)
		if strings.HasPrefix(cleanLine, prefix) {
			result = append(result, cleanLine)
		}
	}
	return result
}

func ParseSearch(rawResponse string) ([]int, error) {
	var response []int
	const SEARCH_PREFIX = "* SEARCH"
	matchedLines := findLinesWithPrefix(rawResponse, SEARCH_PREFIX)

	for _, line := range matchedLines {
		trimmed := strings.TrimPrefix(line, SEARCH_PREFIX)

		fields := strings.FieldsSeq(trimmed)

		for field := range fields {
			parsed, err := strconv.ParseUint(field, 10, 64)
			if err != nil {
				log.Printf("parser: pomijam nieprawidłowy token %q: %v", field, err)
				continue
			}
			response = append(response, int(parsed))
		}
	}
	return response, nil
}
