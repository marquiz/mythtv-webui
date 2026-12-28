package auth

import (
	"sync"
	"time"
)

// limiter allows a burst of events, and after it one per interval.
type limiter struct {
	burst    int
	interval time.Duration

	mu   sync.Mutex
	used int
	// last is when used was last reduced.
	last time.Time
}

// allow tells if an event may happen now, and counts it if so.
func (l *limiter) allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	freed := int(now.Sub(l.last) / l.interval)
	if freed >= l.used {
		l.used = 0
		l.last = now
	} else {
		l.used -= freed
		l.last = l.last.Add(time.Duration(freed) * l.interval)
	}
	if l.used >= l.burst {
		return false
	}
	l.used++
	return true
}
