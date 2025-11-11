package utils

import (
	"fmt"
	"regexp"
	"time"
)

// Attempts to parse a date string in multiple formats
// Supported formats include:
// - "7/15"
// - "07/15"
// - "2025/07/15"
// - "15/07/2025"
// - "2025-07-15"
// - "15-07-2025"
// - "7/15/2025"
// - "07/15/2025"
// Input:
// - value: Date string to parse
// Output:
// - *time.Time: Parsed time pointer if successful, nil otherwise
// - error: Error if parsing fails
func ParseDateFlexible(value string) (*time.Time, error) {
	if value == "" {
		return nil, fmt.Errorf("empty date string")
	}

	// Normalize "7/15/2025" -> "07/15/2025"
	// (month without leading zero)
	reShortMD := regexp.MustCompile(`^(\d{1})/(\d{1,2})(?:/(\d{4}))?$`)
	if reShortMD.MatchString(value) {
		matches := reShortMD.FindStringSubmatch(value)
		month := fmt.Sprintf("%02s", matches[1])
		day := fmt.Sprintf("%02s", matches[2])
		if matches[3] != "" {
			value = fmt.Sprintf("%s/%s/%s", month, day, matches[3])
		} else {
			value = fmt.Sprintf("%s/%s", month, day)
		}
	}

	layouts := []string{
		"_1/_2",      // 7/15
		"01/02",      // 07/15
		"2006/01/02", // 2025/07/15
		"02/01/2006", // 15/07/2025
		"2006-01-02", // 2025-07-15
		"02-01-2006", // 15-07-2025
		"_1/_2/2006", // 7/15/2025
		"01/02/2006", // 07/15/2025
	}

	var lastErr error
	for _, layout := range layouts {
		t, err := time.Parse(layout, value)
		if err == nil {
			return &t, nil
		}
		lastErr = err
	}

	return nil, fmt.Errorf("error parsing date %q: %w", value, lastErr)
}
