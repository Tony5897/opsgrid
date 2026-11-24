package clock

import "time"

// Clock abstracts wall time so domain logic and tests can inject a fixed clock.
type Clock interface {
	Now() time.Time
}

// Real is the production clock; Now returns UTC.
type Real struct{}

func (Real) Now() time.Time { return time.Now().UTC() }
