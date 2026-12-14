package store
import ("sync"; "ums-mdm/control-plane/internal/domain")
type Store struct {
	mu sync.RWMutex
	Devices map[string]*domain.Device; Policies map[string]*domain.Policy
	Commands map[string]*domain.Command; CommandsByDevice map[string][]*domain.Command
	Acks map[string]bool; Audit []domain.AuditEvent; Outbox []domain.Command; Telemetry []domain.TelemetrySnapshot
}
func New() *Store { return &Store{ Devices: map[string]*domain.Device{}, Policies: map[string]*domain.Policy{}, Commands: map[string]*domain.Command{}, CommandsByDevice: map[string][]*domain.Command{}, Acks: map[string]bool{} } }
func (s *Store) SaveDevice(d *domain.Device) { s.mu.Lock(); defer s.mu.Unlock(); s.Devices[d.DeviceID]=d }
func (s *Store) GetDevice(id string) (*domain.Device,bool) { s.mu.RLock(); defer s.mu.RUnlock(); d,ok:=s.Devices[id]; return d,ok }
func (s *Store) SavePolicy(p *domain.Policy) { s.mu.Lock(); defer s.mu.Unlock(); s.Policies[p.PolicyID+":"+p.Version]=p }
func (s *Store) LatestPolicy() *domain.Policy { s.mu.RLock(); defer s.mu.RUnlock(); var latest *domain.Policy; for _,p:=range s.Policies { latest=p }; return latest }
func (s *Store) SaveCommand(c *domain.Command) { s.mu.Lock(); defer s.mu.Unlock(); s.Commands[c.CommandID]=c; s.CommandsByDevice[c.DeviceID]=append(s.CommandsByDevice[c.DeviceID], c); s.Outbox=append(s.Outbox,*c) }
func (s *Store) AppendAudit(e domain.AuditEvent) { s.mu.Lock(); defer s.mu.Unlock(); s.Audit=append(s.Audit,e) }
func (s *Store) PendingFor(deviceID string, lastSeq int) *domain.Command { s.mu.RLock(); defer s.mu.RUnlock(); for _,c:=range s.CommandsByDevice[deviceID] { if c.SequenceID>lastSeq && (c.Status==domain.StatusPending||c.Status==domain.StatusDispatched) { return c } }; return nil }
func (s *Store) AckSeen(key string) bool { s.mu.RLock(); defer s.mu.RUnlock(); return s.Acks[key] }
func (s *Store) MarkAck(key string) { s.mu.Lock(); defer s.mu.Unlock(); s.Acks[key]=true }
