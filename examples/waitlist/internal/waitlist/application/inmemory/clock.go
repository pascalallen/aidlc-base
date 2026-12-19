package inmemory

import "time"

type FixedClock struct {
	Journal *Journal
	Instant time.Time
}

func (c *FixedClock) Now() time.Time {
	c.Journal.Record("now")
	return c.Instant
}
