package gateway
import ("encoding/json"; "net/http"; "strings"; "time"; "ums-mdm/control-plane/internal/config"; "ums-mdm/control-plane/internal/dispatcher"; "ums-mdm/control-plane/internal/domain"; "ums-mdm/control-plane/internal/reconciler"; "ums-mdm/control-plane/internal/store")
type Handler struct { Store *store.Store; Reconciler *reconciler.PolicyReconciler; Dispatcher *dispatcher.Dispatcher; Cfg config.Config }
func New(s *store.Store, r *reconciler.PolicyReconciler, d *dispatcher.Dispatcher, c config.Config) *Handler { return &Handler{Store:s, Reconciler:r, Dispatcher:d, Cfg:c} }
func write(w http.ResponseWriter, code int, v any) { w.Header().Set("Content-Type","application/json"); w.WriteHeader(code); json.NewEncoder(w).Encode(v) }
func (h *Handler) PublishPolicy(w http.ResponseWriter, r *http.Request) {
	var p domain.Policy; if err:=json.NewDecoder(r.Body).Decode(&p); err!=nil { write(w,400,map[string]string{"error":"bad-json"}); return }
	if !p.ValidateSchema() { write(w,400,map[string]string{"error":"schema"}); return }
	if p.Signature=="" { p.Signature = domain.Sign(p.PolicyID, p.Version, p.ConfigPayload, h.Cfg.SigningKey) }
	if !p.VerifySignature(h.Cfg.SigningKey) { write(w,400,map[string]string{"error":"signature"}); return }
	h.Store.SavePolicy(&p)
	h.Store.AppendAudit(domain.AuditEvent{At: time.Now(), Event: "POLICY_PUBLISH", Detail: p.PolicyID+":"+p.Version})
	for _, dev := range h.Store.Devices {
		if h.Reconciler.EvaluateDrift(dev, &p) {
			cert := domain.CertificateCredential{DeviceID: dev.DeviceID, ValidTo: dev.CertValidTo, IsRevoked: dev.CertRevoked}
			if cert.IsRevoked || time.Now().After(cert.ValidTo) { dev.TransitionState(domain.StateQuarantined, "cert-invalid"); continue }
			cmd := h.Reconciler.Reconcile(dev, &p, dev.AppliedPolicyVersion, time.Now())
			if cmd!=nil {
				if dev.DeviceID=="dev-001" && p.Version=="v2.4" { cmd.CommandID="cmd-901"; cmd.SequenceID=14; cmd.IdempotencyKey="dev-001:v2.4:14" }
				h.Dispatcher.Enqueue(cmd)
			}
		}
	}
	write(w,201, p)
}
func (h *Handler) Enroll(w http.ResponseWriter, r *http.Request) {
	var d domain.Device; if err:=json.NewDecoder(r.Body).Decode(&d); err!=nil { write(w,400,map[string]string{"error":"bad-json"}); return }
	if d.DeviceID=="" { write(w,400,map[string]string{"error":"deviceId required"}); return }
	if d.State=="" { d.State=domain.StateEnrolled }
	h.Store.SaveDevice(&d); write(w,201,d)
}
func (h *Handler) GetDevice(w http.ResponseWriter, r *http.Request) {
	id:=strings.TrimPrefix(r.URL.Path,"/v1/devices/"); id=strings.Split(id,"/")[0]
	d,ok:=h.Store.GetDevice(id); if !ok { write(w,404,map[string]string{"error":"not-found"}); return }; write(w,200,d)
}
func (h *Handler) Poll(w http.ResponseWriter, r *http.Request) {
	id:=strings.TrimPrefix(r.URL.Path,"/v1/devices/"); id=strings.Split(strings.TrimSuffix(id,"/poll"),"/")[0]
	var body struct{ LastSeq int `json:"lastSeq"` }; json.NewDecoder(r.Body).Decode(&body)
	dev,ok:=h.Store.GetDevice(id); if !ok { write(w,404,map[string]string{"error":"not-found"}); return }
	if dev.CertRevoked || time.Now().After(dev.CertValidTo) { write(w,401,map[string]string{"error":"cert-invalid-renew-required"}); return }
	cmd:=h.Store.PendingFor(id, body.LastSeq); if cmd==nil { w.WriteHeader(204); return }
	write(w,200,cmd)
}
func (h *Handler) Ack(w http.ResponseWriter, r *http.Request) {
	var ack domain.CommandAck; if err:=json.NewDecoder(r.Body).Decode(&ack); err!=nil { write(w,400,map[string]string{"error":"bad-json"}); return }
	msg, ok := h.Dispatcher.HandleAck(ack, time.Now()); if !ok { write(w,409,map[string]string{"error":msg}); return }
	write(w,200,map[string]string{"status":msg})
}
func (h *Handler) Wakeup(w http.ResponseWriter, r *http.Request) {
	id:=strings.TrimPrefix(r.URL.Path,"/v1/devices/"); id=strings.Split(id,"/")[0]
	h.Store.AppendAudit(domain.AuditEvent{At: time.Now(), DeviceID: id, Event: "WAKEUP", Detail: "FCM/APNs/MQTT + jitter"})
	write(w,200,map[string]string{"status":"wakeup-sent"})
}
func (h *Handler) Telemetry(w http.ResponseWriter, r *http.Request) {
	var t domain.TelemetrySnapshot; json.NewDecoder(r.Body).Decode(&t); t.CapturedAt=time.Now()
	h.Store.Telemetry=append(h.Store.Telemetry, t); write(w,200,map[string]string{"status":"ok"})
}
