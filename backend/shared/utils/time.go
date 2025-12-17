package utils

import "time"

// TimeNowUnixNano returns current time as Unix nanoseconds
// Useful for creating timestamps matching agent SDK format
func TimeNowUnixNano() int64 {
	return time.Now().UnixNano()
}

// TimeNowUnixMilli returns current time as Unix milliseconds
func TimeNowUnixMilli() int64 {
	return time.Now().UnixMilli()
}

// UnixNanoToTime converts Unix nanoseconds to time.Time
func UnixNanoToTime(unixNano int64) time.Time {
	return time.Unix(0, unixNano)
}

// TimeRoundToMinute rounds time down to start of minute
func TimeRoundToMinute(t time.Time) time.Time {
	return t.Truncate(time.Minute)
}

// TimeRoundToSecond rounds time down to start of second
func TimeRoundToSecond(t time.Time) time.Time {
	return t.Truncate(time.Second)
}

// DurationInMilliseconds converts duration to milliseconds as float
func DurationInMilliseconds(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}
