#pragma once
typedef struct { int ok; char error_code[64]; char applied_version[64]; } AckResult;
AckResult os_apply_policy(const char* policy_json, const char* version);
AckResult os_execute_command(const char* cmd_json);
void os_collect_telemetry(char* out, int out_len);
AckResult os_enable_kiosk(const char* mode, const char* allowed_apps_json);
