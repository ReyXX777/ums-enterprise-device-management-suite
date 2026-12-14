#include "agent.h"
#include "wal.h"
#include "os_adapter.h"
#include <stdio.h>
int agent_init_in_order(void){ printf("[agent] initInOrder: wal -> cert -> os-adapter\n"); return wal_open("/var/lib/ums/agent.db"); }
int agent_on_wakeup(const char* s){ printf("[agent] onWakeup %s\n", s); return agent_poll_and_execute(); }
int agent_poll_and_execute(void){
  const char* payload="{\"commandId\":\"cmd-901\",\"seq\":14,\"policyVersion\":\"v2.4\"}";
  wal_enqueue_command("cmd-901",14,payload);
  AckResult r=os_apply_policy("{\"kiosk\":{}}","v2.4");
  if(!r.ok){ agent_enter_degraded_mode(r.error_code); return -1; }
  printf("[agent] applied v2.4, sending signed ACK\n");
  wal_clear_command("cmd-901");
  return 0;
}
void agent_enter_degraded_mode(const char* reason){ printf("[agent] DEGRADED: cached policy, buffer telemetry. reason=%s\n", reason); char tel[512]; os_collect_telemetry(tel,sizeof(tel)); wal_buffer_telemetry(tel); }
int agent_recover_from_corruption(void){ printf("[agent] recoverFromCorruption: rebuild WAL, re-poll\n"); return agent_poll_and_execute(); }
