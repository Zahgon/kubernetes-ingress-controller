package clock

import "time"

type System struct{}

func (System) Now() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }
