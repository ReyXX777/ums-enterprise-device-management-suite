#pragma once
int agent_init_in_order(void);
int agent_on_wakeup(const char* signal);
int agent_poll_and_execute(void);
void agent_enter_degraded_mode(const char* reason);
int agent_recover_from_corruption(void);
