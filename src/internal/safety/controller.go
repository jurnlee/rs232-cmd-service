package safety

import (
	"sync"
	"time"
)

type Controller struct {
	enabled      bool
	debounce     time.Duration
	minInterval  time.Duration
	mu           sync.Mutex
	lastSignalAt time.Time
	lastExecAt   time.Time
}

func NewController(enabled bool, debounceMs int, minIntervalSec int) *Controller {
	return &Controller{
		enabled:     enabled,
		debounce:    time.Duration(debounceMs) * time.Millisecond,
		minInterval: time.Duration(minIntervalSec) * time.Second,
	}
}

func (c *Controller) Allow(now time.Time) (bool, string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.enabled {
		return false, "disabled"
	}
	if !c.lastSignalAt.IsZero() && now.Sub(c.lastSignalAt) < c.debounce {
		c.lastSignalAt = now
		return false, "debounced"
	}
	c.lastSignalAt = now

	if !c.lastExecAt.IsZero() && now.Sub(c.lastExecAt) < c.minInterval {
		return false, "min_interval"
	}
	c.lastExecAt = now
	return true, ""
}
