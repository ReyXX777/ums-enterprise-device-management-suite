#include "agent.h"
#include <unistd.h>
int main(void){ agent_init_in_order(); for(;;){ agent_poll_and_execute(); sleep(30); } return 0; }
