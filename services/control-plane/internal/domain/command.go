package domain
import "time"
func (c *Command) CanRetry(now time.Time) bool { return c.RetryCount < c.MaxRetries && now.Before(c.ExpiresAt) }
func (c *Command) MarkDispatched(now time.Time) { c.Status = StatusDispatched; _ = now }
