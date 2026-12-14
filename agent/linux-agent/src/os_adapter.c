#include "os_adapter.h"
#include <string.h>
#include <stdio.h>
AckResult os_apply_policy(const char* policy_json, const char* version){ (void)policy_json; AckResult r={1,"",""}; strncpy(r.applied_version, version, sizeof(r.applied_version)-1); return r; }
AckResult os_execute_command(const char* cmd_json){ (void)cmd_json; AckResult r={1,"",""}; return r; }
void os_collect_telemetry(char* out, int out_len){ snprintf(out, out_len, "{\"batteryPct\":87,\"freeStorageBytes\":12345678,\"networkType\":\"WIFI\",\"agentHealth\":\"OK\"}"); }
AckResult os_enable_kiosk(const char* mode, const char* allowed){ (void)mode; (void)allowed; AckResult r={1,"",""}; return r; }
