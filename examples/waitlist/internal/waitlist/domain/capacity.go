package domain

import "fmt"

const maxCapacity = 2147483647

type Capacity struct {
	value int
}

func NewCapacity(raw int64) (Capacity, error) {
	if raw < 1 || raw > maxCapacity {
		return Capacity{}, fmt.Errorf("%w: capacity must be from 1 to %d", ErrInvalidInput, maxCapacity)
	}
	return Capacity{value: int(raw)}, nil
}

func (c Capacity) Int() int {
	return c.value
}
