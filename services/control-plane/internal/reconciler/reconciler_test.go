package reconciler
import ("testing"; "time"; "ums-mdm/control-plane/internal/domain")
func TestDriftAndReconcile(t *testing.T){
	r:=New("k"); dev:=&domain.Device{DeviceID:"d1", AppliedPolicyVersion:"v2.3", State: domain.StateCompliant, LastSeq: 13}
	p:=&domain.Policy{PolicyID:"pol", Version:"v2.4", SchemaVersion: 2, ConfigPayload: map[string]any{"a":1}}
	if !r.EvaluateDrift(dev,p) { t.Fatal("expected drift") }
	cmd:=r.Reconcile(dev,p,"v2.3", time.Now()); if cmd==nil || cmd.SequenceID!=14 { t.Fatalf("expected seq 14 got %+v", cmd) }
	if cmd.IdempotencyKey!="d1:v2.4:14" { t.Fatal("idempotency key") }
	dev.AppliedPolicyVersion="v2.4"; if r.EvaluateDrift(dev,p) { t.Fatal("should be compliant") }
}
func TestNoDrift(t *testing.T){
	r:=New("k"); dev:=&domain.Device{AppliedPolicyVersion:"v2.4", State: domain.StateCompliant}
	p:=&domain.Policy{Version:"v2.4"}; if r.Reconcile(dev,p,"v2.4", time.Now())!=nil { t.Fatal("no command when compliant") }
}
