package reconciler
import ("fmt"; "time"; "ums-mdm/control-plane/internal/domain")
type PolicyReconciler struct{ SigningKey string }
func New(signingKey string) *PolicyReconciler { return &PolicyReconciler{SigningKey: signingKey} }
func (r *PolicyReconciler) EvaluateDrift(d *domain.Device, desired *domain.Policy) bool {
	if desired==nil { return false }
	return d.AppliedPolicyVersion != desired.Version || d.State != domain.StateCompliant
}
func (r *PolicyReconciler) Reconcile(d *domain.Device, desired *domain.Policy, reportedVersion string, now time.Time) *domain.Command {
	if !r.EvaluateDrift(d, desired) { return nil }
	_ = reportedVersion
	seq := d.LastSeq + 1
	cmd := &domain.Command{
		CommandID: fmt.Sprintf("cmd-%d", now.UnixNano()%1000000),
		DeviceID: d.DeviceID, Type: domain.CmdApplyPolicy, SequenceID: seq,
		TimeoutSec: 60, MaxRetries: 5, Status: domain.StatusPending,
		ExpiresAt: now.Add(10*time.Minute), PolicyVersion: desired.Version,
		IdempotencyKey: fmt.Sprintf("%s:%s:%d", d.DeviceID, desired.Version, seq),
	}
	return cmd
}
