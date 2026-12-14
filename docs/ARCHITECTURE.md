# Architecture 

## Layers 

1. **Entrypoints**: `dashboard/`, `services/control-plane/cmd/server/`, `agent/*/main`
2. **Gateway / Handlers**: HTTP + mTLS, schema/signature gate, rate-limit + jitter
3. **Orchestrators**: `CommandDispatcher` (retry/backoff), `PolicyReconciler` (drift)
4. **Domain**: `Device`, `Policy`, `Command`, `CommandAck`, `TelemetrySnapshot`, `CertificateCredential` — pure, no I/O
5. **Adapters**: `OsManagementAdapter` — Android / Apple / Windows-Linux / Linux-POS
6. **Stores**: Postgres (state + outbox), Kafka + Redis (events), S3 WORM (audit/OTA), TimescaleDB/ClickHouse (telemetry)

No circular imports: domain never imports dispatcher/store; adapters never import gateway.

## Invariants

- Desired state is the only source of truth for policy; reported state is evidence.
- Every command: `sequence_id` monotonic per device, `idempotency_key = device_id:policy_version:sequence_id`.
- ACK must carry signature; duplicate ACK with same key is a no-op (not a double-apply).
- Cert invalid/revoked -> `QUARANTINED` path, never execute.
- Degraded agent uses cached policy + buffers telemetry in SQLite WAL, recovers on reconnect.

## Observability

Every log line: `level, ts, trace_id, device_id, command_id, tenant_id, msg`. Metrics: `reconcile_drift_total`, `command_dispatch_latency_ms`, `ack_success_total`, `cert_renewal_total`, `device_compliant_ratio`.
