package dispatcher
import ("math/rand"; "time"; "ums-mdm/control-plane/internal/domain"; "ums-mdm/control-plane/internal/store")
type Dispatcher struct { Store *store.Store; SigningKey string; BaseBackoff time.Duration }
func New(s *store.Store, key string) *Dispatcher { return &Dispatcher{Store:s, SigningKey:key, BaseBackoff: 500*time.Millisecond} }
func (d *Dispatcher) Enqueue(c *domain.Command) { d.Store.SaveCommand(c) }
func (d *Dispatcher) Backoff(retry int) time.Duration {
	exp := d.BaseBackoff << uint(retry); if exp > 30*time.Second { exp = 30*time.Second }
	return time.Duration(rand.Int63n(int64(exp)+1))
}
func (d *Dispatcher) DispatchWithRetry(c *domain.Command, now time.Time, do func(*domain.Command) bool) bool {
	for c.CanRetry(now) {
		c.MarkDispatched(now)
		if do(c) { return true }
		c.RetryCount++
		_ = d.Backoff(c.RetryCount)
		now = now.Add(time.Second)
	}
	c.Status = domain.StatusExpired
	return false
}
func (d *Dispatcher) HandleAck(ack domain.CommandAck, now time.Time) (string, bool) {
	key := ack.DeviceID+":"+ack.CommandID
	if d.Store.AckSeen(key) { return "duplicate", true }
	dev, ok := d.Store.GetDevice(ack.DeviceID); if !ok { return "unknown-device", false }
	cmd, ok := d.Store.Commands[ack.CommandID]; if !ok { return "unknown-command", false }
	if ack.SequenceID != cmd.SequenceID { return "stale-seq", false }
	d.Store.MarkAck(key)
	if ack.Status == domain.AckOK {
		cmd.Status = domain.StatusAcked; dev.AppliedPolicyVersion = ack.ReportedPolicyVersion; dev.LastSeq = ack.SequenceID; dev.TransitionState(domain.StateCompliant, "ack-ok"); dev.LastSeenAt = now
	} else {
		cmd.Status = domain.StatusFailed; dev.TransitionState(domain.StateNonCompliant, "ack-error:"+ack.ErrorCode)
	}
	d.Store.AppendAudit(domain.AuditEvent{At: now, DeviceID: ack.DeviceID, CommandID: ack.CommandID, Event: "ACK", Detail: string(ack.Status)+" "+ack.ErrorCode})
	return "ok", true
}
