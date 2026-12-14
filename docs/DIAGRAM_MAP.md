# Diagram -> Code Map (Master Reference)

## 1. Class 
|  class | Code |
|---|---|
| PolicyReconciler | `services/control-plane/internal/reconciler/reconciler.go` — `Reconcile()`, `EvaluateDrift()` |
| Policy | `internal/domain/policy.go` — `ValidateSchema()`, `VerifySignature()` |
| Device | `internal/domain/types.go` — `TransitionState()`, `IsCompliant()` |
| CommandDispatcher | `internal/dispatcher/dispatcher.go` — `Enqueue()`, `DispatchWithRetry()`, `HandleAck()` |
| MdmAgentService | `agent/linux-agent/src/agent.c` + `agent/android-agent/.../MdmAgentService.kt` — `initInOrder()`, `onWakeup()`, `pollAndExecute()`, `enterDegradedMode()`, `recoverFromCorruption()` |
| Command | `internal/domain/command.go` — `CanRetry()`, `MarkDispatched()` |
| TelemetrySnapshot | `internal/domain/types.go`, `proto/ums_mdm.proto` |
| CertificateCredential | `internal/domain/cert.go` — `NeedsRenewal()` |
| CommandAck | `internal/domain/types.go` |
| OsManagementAdapter (interface) | `agent/android-agent/.../OsManagementAdapter.kt`, `agent/apple-adapter/AppleMdmAdapter.swift`, `agent/windows-adapter/WindowsLinuxAdapter.cs`, `agent/linux-agent/src/os_adapter.h` |
| AndroidEnterpriseAdapter / AppleMdmAdapter / WindowsLinuxAdapter | Same files — `applyPolicy()`, `executeCommand()`, `collectTelemetry()`, `enableKiosk()` |

Relations preserved: Reconciler `comparesAgainst` Policy, `readsState` Device, `creates` Command; Device `emits` Telemetry, `authenticatesWith` Certificate; Command `produces` CommandAck (0..1); Agent `delegatesTo` Adapter; Dispatcher `processes` Ack, Agent `sends` Ack.

## 2. Flow
Start: Desired Policy Updated / Heartbeat Due
-> cert valid? No -> Trigger Cert Renewal via Bootstrap/PKI -> No -> QUARANTINED
-> State Reconciler: Compare Desired vs Reported -> drift? No -> COMPLIANT
-> Persist Command with Idempotency Key + Sequence ID -> Send Wakeup: FCM/APNs/MQTT + Jitter
-> Device reachable? No -> DEGRADED: Cached Policy + Buffer Telemetry -> retry budget?
-> Validate Schema, Version & Signature -> Invalid -> NACK + Audit
-> Execute via OS Adapter -> Fail -> Rollback + Error Code -> retry? Yes -> Exponential Backoff + Full Jitter -> re-poll
-> Success -> Signed ACK + Reported State -> Persist New State + Audit -> COMPLIANT + Heartbeat
-> Retry exhausted -> EXPIRED/FAILED + Audit -> Non-Compliant / Escalated

Implemented in: `reconciler.go` (drift), `dispatcher.go` (persist/retry/backoff), `gateway/handler.go` (cert + validate), `agent/*` (degraded/WAL).

## 3. Sequence 
Steps 1-18 mapped in `tests/e2e_demo.py` and `docs/API.md`:
1 Admin Publish v2.4 -> 2 Persist Desired + Audit -> 3 Detect drift -> 4 Enqueue cmd-901 seq=14 -> 5 Wakeup -> 6 FCM/APNs/MQTT -> 7 Jitter + mTLS -> 8 POST /poll last_seq=13 -> 9 Fetch pending + authz -> 10 200 OK Command seq=14 sig -> 11 Verify sig/schema + WAL -> 12 applyPolicy v2.4 -> 13 Result OK applied=v2.4 -> 14 POST /ack seq=14 OK -> 15 Verify ACK sig + idempotency -> 16 Atomic reported=v2.4 COMPLIANT -> 17 200 ACK committed -> 18 Clear WAL.
