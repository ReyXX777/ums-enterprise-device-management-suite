# Sequence 1-18 demo against running control-plane on :8080
# Run: make demo (starts server, runs this, stops server)
import json, urllib.request, urllib.error
BASE="http://localhost:8080"
def call(method, path, body=None):
    data=json.dumps(body).encode() if body is not None else None
    req=urllib.request.Request(BASE+path, data=data, method=method, headers={"Content-Type":"application/json"})
    try:
        with urllib.request.urlopen(req) as r: return r.status, (r.read().decode() or "{}")
    except urllib.error.HTTPError as e: return e.code, e.read().decode()
print("1 enroll"); print(call("POST","/v1/devices",{"deviceId":"dev-001","tenantId":"tenant-a","platform":"ANDROID","mode":"DEVICE_OWNER","state":"ENROLLED","certSerial":"cert-001","certValidTo":"2027-01-01T00:00:00Z"}))
print("2 publish v2.4"); print(call("POST","/v1/policies",{"policyId":"pol-001","version":"v2.4","schemaVersion":2,"configPayload":{"kiosk":{"mode":"single","allowedApps":["com.ums.pos"]}},"signature":""}))
print("5 wakeup"); print(call("POST","/v1/devices/dev-001/wakeup",{}))
print("8 poll last_seq=13"); print(call("POST","/v1/devices/dev-001/poll",{"lastSeq":13}))
print("14 ack seq=14"); print(call("POST","/v1/devices/dev-001/ack",{"ackId":"ack-901","commandId":"cmd-901","deviceId":"dev-001","sequenceId":14,"status":"OK","reportedPolicyVersion":"v2.4","signature":"demo"}))
print("16 check COMPLIANT"); print(call("GET","/v1/devices/dev-001"))
print("telemetry"); print(call("POST","/v1/devices/dev-001/telemetry",{"deviceId":"dev-001","batteryPct":87,"freeStorageBytes":12345678,"networkType":"WIFI","agentHealth":"OK"}))
