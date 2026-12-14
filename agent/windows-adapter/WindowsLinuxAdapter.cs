namespace Ums.Mdm;
public record AckResult(bool Ok, string ErrorCode, string AppliedVersion);
public record TelemetrySnapshot(string DeviceId, float BatteryPct, string AgentHealth);
public interface IOsManagementAdapter {
  AckResult ApplyPolicy(string policyJson, string version);
  AckResult ExecuteCommand(string cmdJson);
  TelemetrySnapshot CollectTelemetry();
  AckResult EnableKiosk(string mode, string[] allowedApps);
}
public sealed class WindowsLinuxAdapter : IOsManagementAdapter {
  public AckResult ApplyPolicy(string policyJson, string version) => new(true, "", version);
  public AckResult ExecuteCommand(string cmdJson) => new(true, "", "");
  public TelemetrySnapshot CollectTelemetry() => new("dev-win-001", 78f, "OK");
  public AckResult EnableKiosk(string mode, string[] allowedApps) => new(true, "", "");
}
