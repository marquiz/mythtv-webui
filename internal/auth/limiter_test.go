package auth

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestLimiter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := limiter{burst: 3, interval: time.Second}
		for _, step := range []struct {
			wait time.Duration
			want int
		}{
			{0, 3},
			{900 * time.Millisecond, 0},
			{100 * time.Millisecond, 1},
			{2500 * time.Millisecond, 2},
			// The half second left over counts.
			{500 * time.Millisecond, 1},
			{time.Hour, 3},
		} {
			time.Sleep(step.wait)
			got := 0
			for range 5 {
				if l.allow() {
					got++
				}
			}
			if got != step.want {
				t.Errorf("after %v: got %d, want %d", step.wait, got, step.want)
			}
		}
	})
}
