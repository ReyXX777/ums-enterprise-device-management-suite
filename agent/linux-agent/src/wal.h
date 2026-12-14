#pragma once
int wal_open(const char* path);
int wal_enqueue_command(const char* command_id, int seq, const char* payload_json);
int wal_clear_command(const char* command_id);
int wal_buffer_telemetry(const char* telemetry_json);
void wal_close(void);
