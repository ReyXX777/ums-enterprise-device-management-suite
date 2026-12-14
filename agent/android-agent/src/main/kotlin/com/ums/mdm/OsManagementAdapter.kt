package com.ums.mdm
data class AckResult(val ok: Boolean, val errorCode: String = "", val appliedVersion: String = "")
data class TelemetrySnapshot(val deviceId: String, val batteryPct: Float, val freeStorageBytes: Long, val networkType: String, val agentHealth: String)
interface OsManagementAdapter {
  fun applyPolicy(policyJson: String, version: String): AckResult
  fun executeCommand(cmdJson: String): AckResult
  fun collectTelemetry(): TelemetrySnapshot
  fun enableKiosk(mode: String, allowedApps: List<String>): AckResult
}
