# API — Control Plane

## Publish Policy
`POST /v1/policies`
```json
{"policyId":"pol-001","version":"v2.4","schemaVersion":2,"configPayload":{"kiosk":{"mode":"single","allowedApps":["com.ums.pos"]}},"signature":""}
```
Signature is HMAC-SHA256 over `policyId+version+configPayload` with `SIGNING_KEY` in demo. Production: Vault/EJBCA Ed25519.

## Enroll Device
`POST /v1/devices`
```json
{"deviceId":"dev-001","tenantId":"tenant-a","platform":"ANDROID","mode":"DEVICE_OWNER","certSerial":"cert-001","certValidTo":"2027-01-01T00:00:00Z"}
```

## Agent Poll 
`POST /v1/devices/{id}/poll`
```json
{"lastSeq":13}
```
Returns `200` with `Command {commandId:"cmd-901", sequenceId:14, signature:"..."}` or `204` if none.

## Agent ACK 
`POST /v1/devices/{id}/ack`
```json
{"ackId":"ack-901","commandId":"cmd-901","sequenceId":14,"status":"OK","reportedPolicyVersion":"v2.4","signature":"..."}
```
Server verifies ACK signature + idempotency, atomically updates `reported_version=v2.4`, `status=COMPLIANT`, appends audit, commits outbox.

## Wakeup
`POST /v1/devices/{id}/wakeup` -> enqueues FCM/APNs/MQTT wakeup (logged in demo, gateway in prod).

## Telemetry
`POST /v1/devices/{id}/telemetry` -> `TelemetrySnapshot` (battery, storage, network, location, agentHealth).

Errors: `400` schema/signature, `401` mTLS/cert, `409` stale seq / duplicate, `410` expired, `404` device/policy.
