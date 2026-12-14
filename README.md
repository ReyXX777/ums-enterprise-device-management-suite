# Unified Device Manager — UMS-MDM

Single-pane-of-glass Unified Mobile / Endpoint Management: reconcile **desired vs. reported** state, dispatch signed, idempotent commands, and enforce compliance across Android, iOS, Windows and Linux fleets.

reference:
- **Class ** -> `services/control-plane/internal/domain/` + `agent/*` adapters
- **Flow** -> `services/control-plane/internal/reconciler/` + `internal/dispatcher/` + `agent/linux-agent/`
- **Sequence  (Policy v2.4, cmd 901, seq 14)** -> `docs/DIAGRAM_MAP.md` + `tests/e2e_demo.py` + `docs/API
## Quickstart

```bash
make demo        # build + run Go control-plane on :8080, run e2e sequence demo
make build-all   # Go + C++ realtime + C Linux agent
make test        # Go unit tests
docker compose up -d   # Postgres 16 + Redis + Kafka (KRaft) + MinIO (S3/WORM)
```

Demo flow (mirrors sequence 1-18):
1. Enroll device `dev-001` (Android, DeviceOwner)
2. Publish Policy `v2.4` -> reconciler detects drift
3. Enqueue Command `cmd-901`, seq `14` -> wakeup via Push/MQTT gateway
4. Agent polls `POST /v1/devices/{id}/poll` with `last_seq=13`
5. Agent verifies signature/schema, executes via `OsManagementAdapter`, sends signed ACK
6. Control plane atomically sets `reported_version=v2.4`, `status=COMPLIANT`, clears WAL

## Tech 

| Layer | Language | Core |
|---|---|---|
| Real-Time Modules | C++20 | Boost.Asio / epoll / io_uring, lock-free ring buffer, OpenSSL mTLS, Protobuf, gRPC |
| Linux Terminal / Embedded | C (C17/C23) | POSIX, systemd / sd-bus, libcurl / mbedTLS, SQLite WAL, Netlink/udev |
| Android DPC Agent | Kotlin | DevicePolicyManager, Keystore/StrongBox, WorkManager, Retrofit/OkHttp mTLS |
| iOS / Windows Adapters | Swift / C# (.NET) | Apple MDM + APNs, Windows CSP / OMA-DM / WMI |
| API Gateway / Edge | Go | gRPC + REST, mTLS X.509, rate-limit + jitter |
| Control Plane / Reconciler | Go | State-machine workers, OIDC/SAML + RBAC, Vault/EJBCA PKI |
| Streaming / Queues | Kafka (KRaft) + Redis | Outbox, streams, DLQ, Schema Registry |
| Storage | SQL | PostgreSQL 19+, TimescaleDB/ClickHouse, S3 WORM |
| Infra | Kubernetes + Terraform | K8s 1.37+, Helm, multi-AZ HA |
| Observability | OpenTelemetry | Prometheus + Grafana, Loki/OpenSearch, Tempo/Jaeger, Falco |
| Dashboard | TypeScript | React / Next.js, TanStack Query, WebSockets |

## Layout — 

```
dashboard/                  -> calls gateway/control-plane only
services/control-plane/     -> gateway -> dispatcher -> reconciler -> domain -> store
services/realtime-cpp/      -> lock-free hot path, no dependency on control-plane
agent/linux-agent/          -> C daemon: WAL -> poll -> OsManagementAdapter -> ACK
agent/android-agent/        -> Kotlin DPC: same contract as Linux agent
agent/apple-adapter/        -> Swift: same OsManagementAdapter contract
agent/windows-adapter/     -> C# : same OsManagementAdapter contract
proto/                      -> single source of truth for wire types
db/migrations/             -> Postgres schema, RLS multi-tenancy, outbox
infra/                      -> K8s + Terraform
```

Rules: modules talk via interfaces/contracts, functions are single-responsibility, config is externalized (`config/config.example.yaml` + `.env`), every boundary logs `trace_id / device_id / command_id`.

## API 

- `POST /v1/policies` — publish desired policy
- `POST /v1/devices` — enroll
- `GET /v1/devices/{id}` — reported state
- `POST /v1/devices/{id}/poll` — agent poll, `last_seq`
- `POST /v1/devices/{id}/ack` — signed ACK / NACK
- `POST /v1/devices/{id}/wakeup` — FCM/APNs/MQTT wakeup
- `GET /healthz` — liveness

## Security 

- No command executes without schema + version + signature verification.
- Commands are idempotent: `(device_id, sequence_id, idempotency_key)` is unique.
- Sequence is monotonic per device; stale `seq <= last_seq` is rejected.
- Cert `revoked` or `needsRenewal(now, threshold)` -> renewal via Bootstrap/PKI before reconcile.
- Audit log is append-only; state transitions are atomic with outbox publish.
