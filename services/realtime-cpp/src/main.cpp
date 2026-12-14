#include "ums/dispatcher.hpp"
#include <iostream>
int main(){
  ums::CommandDispatcher d([](const ums::CommandMsg& c){ std::cout<<"dispatch "<<c.command_id<<" seq="<<c.sequence_id<<"\n"; return true; });
  ums::Watchdog w(std::chrono::milliseconds(5000)); w.heartbeat();
  ums::CommandMsg c; c.command_id="cmd-901"; c.device_id="dev-001"; c.sequence_id=14; c.policy_version="v2.4"; c.expires_at=std::chrono::steady_clock::now()+std::chrono::minutes(10);
  d.enqueue(c); d.drain(); std::cout<<"watchdog expired="<<w.expired()<<"\n"; return 0;
}
