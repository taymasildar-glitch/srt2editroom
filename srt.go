package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Cue struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}

// ParseSRT reads a SubRip file into cues. It accepts comma or dot
// milliseconds, an optional cue number, multi-line text and a BOM.
func ParseSRT(data []byte) ([]Cue, error) {
	text := strings.TrimPrefix(string(data), "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	var cues []Cue
	for _, block := range strings.Split(text, "\n\n") {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		arrow := -1
		for i, l := range lines {
			if strings.Contains(l, "-->") {
				arrow = i
				break
			}
		}
		if arrow < 0 {
			continue
		}
		parts := strings.SplitN(lines[arrow], "-->", 2)
		start, err := parseTime(parts[0])
		if err != nil {
			return nil, fmt.Errorf("реплика %q: %w", strings.TrimSpace(lines[arrow]), err)
		}
		end, err := parseTime(strings.Fields(parts[1])[0])
		if err != nil {
			return nil, fmt.Errorf("реплика %q: %w", strings.TrimSpace(lines[arrow]), err)
		}
		body := strings.TrimSpace(strings.Join(lines[arrow+1:], "\n"))
		if body == "" {
			continue
		}
		if end <= start {
			return nil, fmt.Errorf("реплика %q: конец не позже начала", body)
		}
		cues = append(cues, Cue{Start: start, End: end, Text: body})
	}
	if len(cues) == 0 {
		return nil, errors.New("в файле не найдено ни одной реплики")
	}
	return cues, nil
}

func parseTime(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errors.New("пустое время")
	}
	// Milliseconds after , or . at the end.
	frac := 0.0
	if i := strings.LastIndexAny(s, ",."); i >= 0 {
		ms, err := strconv.Atoi(s[i+1:])
		if err != nil {
			return 0, fmt.Errorf("плохие миллисекунды в %q", s)
		}
		frac = float64(ms) / 1000
		s = s[:i]
	}
	parts := strings.Split(s, ":")
	if len(parts) > 3 {
		return 0, fmt.Errorf("плохое время %q", s)
	}
	total := 0.0
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return 0, fmt.Errorf("плохое время в %q", s)
		}
		total = total*60 + float64(n)
	}
	return total + frac, nil
}
