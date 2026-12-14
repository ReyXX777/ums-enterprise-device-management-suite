package domain
import "time"
type PlatformType string
const (
	PlatformAndroid PlatformType = "ANDROID"
	PlatformIOS     PlatformType = "IOS"
	PlatformWindows PlatformType = "WINDOWS"
	PlatformLinux   PlatformType = "LINUX"
)
type ManagementMode string
const ( ModeDeviceOwner ManagementMode = "DEVICE_OWNER"; ModeProfileOwner ManagementMode = "PROFILE_OWNER"; ModeUnmanaged ManagementMode = "UNMANAGED" )
type LifecycleState string
const ( StateEnrolled LifecycleState = "ENROLLED"; StateCompliant LifecycleState = "COMPLIANT"; StateNonCompliant LifecycleState = "NON_COMPLIANT"; StateDegraded LifecycleState = "DEGRADED"; StateQuarantined LifecycleState = "QUARANTINED" )
type CommandType string
const ( CmdApplyPolicy CommandType = "APPLY_POLICY"; CmdExecute CommandType = "EXECUTE_COMMAND"; CmdLock CommandType = "LOCK"; CmdWipe CommandType = "WIPE"; CmdEnableKiosk CommandType = "ENABLE_KIOSK" )
type CommandStatus string
const ( StatusPending CommandStatus = "PENDING"; StatusDispatched CommandStatus = "DISPATCHED"; StatusAcked CommandStatus = "ACKED"; StatusFailed CommandStatus = "FAILED"; StatusExpired CommandStatus = "EXPIRED" )
type AckStatus string
const ( AckOK AckStatus = "OK"; AckError AckStatus = "ERROR"; AckNack AckStatus = "NACK" )
type Device struct {
	DeviceID string `json:"deviceId"`; TenantID string `json:"tenantId"`; Platform PlatformType `json:"platform"`
	Mode ManagementMode `json:"mode"`; State LifecycleState `json:"state"`
	AppliedPolicyVersion string `json:"appliedPolicyVersion"`; LastSeenAt time.Time `json:"lastSeenAt"`
	CertSerial string `json:"certSerial"`; CertValidTo time.Time `json:"certValidTo"`; CertRevoked bool `json:"certRevoked"`
	LastSeq int `json:"lastSeq"`
}
func (d *Device) TransitionState(next LifecycleState, reason string) { d.State = next; _ = reason }
func (d *Device) IsCompliant(desiredVersion string) bool { return d.AppliedPolicyVersion == desiredVersion && d.State == StateCompliant }
type Policy struct {
	PolicyID string `json:"policyId"`; Version string `json:"version"`; SchemaVersion int `json:"schemaVersion"`
	ConfigPayload map[string]any `json:"configPayload"`; Signature string `json:"signature"`
}
type Command struct {
	CommandID string `json:"commandId"`; DeviceID string `json:"deviceId"`; Type CommandType `json:"type"`
	SequenceID int `json:"sequenceId"`; TimeoutSec int `json:"timeoutSec"`; MaxRetries int `json:"maxRetries"`
	RetryCount int `json:"retryCount"`; Status CommandStatus `json:"status"`; ExpiresAt time.Time `json:"expiresAt"`
	IdempotencyKey string `json:"idempotencyKey"`; PolicyVersion string `json:"policyVersion"`
}
type TelemetrySnapshot struct {
	DeviceID string `json:"deviceId"`; CapturedAt time.Time `json:"capturedAt"`; BatteryPct float64 `json:"batteryPct"`
	FreeStorageBytes int64 `json:"freeStorageBytes"`; NetworkType string `json:"networkType"`; Location string `json:"location"`; AgentHealth string `json:"agentHealth"`
}
type CertificateCredential struct {
	CertSerial string; DeviceID string; ValidFrom time.Time; ValidTo time.Time; IsRevoked bool
}
type CommandAck struct {
	AckID string `json:"ackId"`; CommandID string `json:"commandId"`; DeviceID string `json:"deviceId"`
	SequenceID int `json:"sequenceId"`; Status AckStatus `json:"status"`; ErrorCode string `json:"errorCode"`
	ReportedPolicyVersion string `json:"reportedPolicyVersion"`; Signature string `json:"signature"`; ExecutedAt time.Time `json:"executedAt"`
}
type AuditEvent struct { At time.Time `json:"at"`; TraceID string `json:"traceId"`; DeviceID string `json:"deviceId"`; CommandID string `json:"commandId"`; Event string `json:"event"`; Detail string `json:"detail"` }
