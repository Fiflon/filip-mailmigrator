package parser

import (
	"log"
	"strconv"
	"strings"
)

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
