package cxabihostoperatingsystem

import "time"

// CxAbiHostOperatingSystemClockMonotonicMakeFof returns a clock that gives the nanoseconds since the call,
// for the counts of a host. It never goes back.
func CxAbiHostOperatingSystemClockMonotonicMakeFof() func() int64 {
	start := time.Now()
	return func() int64 {
		return time.Since(start).Nanoseconds()
	}
}
