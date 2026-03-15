package ai

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// parseTaggedInt extracts an integer value from output formatted like "TAG:123".
//
// It is tolerant to whitespace and extra text, e.g.:
// - "TARGET_ID:2"
// - "TARGET_ID: 2\n"
// - "some text TARGET_ID:2"
func parseTaggedInt(tag string, output string) (int, error) {
	out := strings.TrimSpace(output)
	if out == "" {
		return 0, fmt.Errorf("empty output")
	}

	pattern := fmt.Sprintf(`(?i)\b%s\s*:\s*(-?\d+)`, regexp.QuoteMeta(tag))
	re := regexp.MustCompile(pattern)
	m := re.FindStringSubmatch(out)
	if len(m) < 2 {
		return 0, fmt.Errorf("tag %q not found in output: %q", tag, out)
	}

	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, fmt.Errorf("failed to parse %q as int: %w", m[1], err)
	}
	return n, nil
}
