package misscache

import "time"

// SetNow replaces the clock, so tests can move time forward deterministically.
func (c *Cache) SetNow(nowFunc func() time.Time) {
	c.nowFunc = nowFunc
}
