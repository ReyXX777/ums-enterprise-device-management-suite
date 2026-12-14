package com.ums.mdm
class AndroidEnterpriseAdapter : OsManagementAdapter {
  override fun applyPolicy(policyJson: String, version: String): AckResult {
    return AckResult(true, appliedVersion = version)
  }
  override fun executeCommand(cmdJson: String): AckResult = AckResult(true)
  override fun collectTelemetry(): TelemetrySnapshot = TelemetrySnapshot("dev-001", 87f, 12345678L, "WIFI", "OK")
  override fun enableKiosk(mode: String, allowedApps: List<String>): AckResult {
    return AckResult(true)
  }
}
