package domain

import "errors"

var (
	ErrInvalidInput    = errors.New("invalid input")
	ErrUnknownWaitlist = errors.New("unknown waitlist")
	ErrRepeatedEmail   = errors.New("email already holds an entry on this waitlist")
	ErrFullWaitlist    = errors.New("waitlist is full")
	ErrEmptyWaitlist   = errors.New("waitlist has no waiting entry")
)
