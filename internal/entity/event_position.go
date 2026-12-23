package entity

import (
	"strconv"
	"strings"
)

type EventPosition string

func (p EventPosition) Follows(other EventPosition) bool {
	milliseconds, sequence := p.parts()
	otherMilliseconds, otherSequence := other.parts()

	if milliseconds != otherMilliseconds {
		return milliseconds > otherMilliseconds
	}

	return sequence > otherSequence
}

func (p EventPosition) parts() (int64, int64) {
	milliseconds, sequence, _ := strings.Cut(string(p), "-")

	return positionPart(milliseconds), positionPart(sequence)
}

func positionPart(raw string) int64 {
	parsed, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0
	}

	return parsed
}
