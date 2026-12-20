package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const maxEmailLength = 254

type Email struct {
	value string
}

func NewEmail(raw string) (Email, error) {
	normalised := strings.ToLower(strings.TrimSpace(raw))
	if utf8.RuneCountInString(normalised) > maxEmailLength {
		return Email{}, fmt.Errorf("%w: email is longer than %d characters", ErrInvalidInput, maxEmailLength)
	}
	if strings.Count(normalised, "@") != 1 {
		return Email{}, fmt.Errorf("%w: email must hold exactly one @", ErrInvalidInput)
	}
	local, host, _ := strings.Cut(normalised, "@")
	if local == "" || host == "" {
		return Email{}, fmt.Errorf("%w: email needs a part on each side of the @", ErrInvalidInput)
	}
	return Email{value: normalised}, nil
}

func (e Email) String() string {
	return e.value
}
