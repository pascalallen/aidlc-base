package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const maxWaitlistNameLength = 200

type WaitlistName struct {
	value string
}

func NewWaitlistName(raw string) (WaitlistName, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return WaitlistName{}, fmt.Errorf("%w: name is empty", ErrInvalidInput)
	}
	if utf8.RuneCountInString(trimmed) > maxWaitlistNameLength {
		return WaitlistName{}, fmt.Errorf("%w: name is longer than %d characters", ErrInvalidInput, maxWaitlistNameLength)
	}
	return WaitlistName{value: trimmed}, nil
}

func (n WaitlistName) String() string {
	return n.value
}
