package dispatcher
import ("testing"; "time"; "ums-mdm/control-plane/internal/domain"; "ums-mdm/control-plane/internal/store")
func TestCanRetryAndAckIdempotent(t *testing.T){
	s:=store.New(); d:=New(s,"k")
	dev:=&domain.Device{DeviceID:"d1", State: domain.StateEnrolled, LastSeq: 13}; s.SaveDevice(dev)
	cmd:=&domain.Command{CommandID:"cmd-901", DeviceID:"d1", SequenceID: 14, MaxRetries: 2, ExpiresAt: time.Now().Add(time.Minute)}; s.SaveCommand(cmd)
	if !cmd.CanRetry(time.Now()) { t.Fatal("can retry") }
	ack:=domain.CommandAck{AckID:"a1", CommandID:"cmd-901", DeviceID:"d1", SequenceID: 14, Status: domain.AckOK, ReportedPolicyVersion:"v2.4"}
	if _,ok:=d.HandleAck(ack, time.Now()); !ok { t.Fatal("ack should succeed") }
	if _,ok:=d.HandleAck(ack, time.Now()); !ok { t.Fatal("duplicate ack must be idempotent no-op") }
	if dev.State!=domain.StateCompliant { t.Fatal("device should be compliant") }
}
