#include "ums/dispatcher.hpp"
#include <random>
#include <thread>
namespace ums {
long CommandDispatcher::backoffMs(int retry){ long base=500L<<retry; if(base>30000) base=30000; static thread_local std::mt19937 rng{std::random_device{}()}; std::uniform_int_distribution<long> d(0, base); return d(rng); }
void CommandDispatcher::drain(){
  while(auto opt=queue_.pop()){
    auto c=*opt;
    while(c.retry_count < c.max_retries && std::chrono::steady_clock::now() < c.expires_at){
      if(send_(c)) break;
      c.retry_count++;
      std::this_thread::sleep_for(std::chrono::milliseconds(backoffMs(c.retry_count)));
    }
  }
}
void CommandDispatcher::handleAck(const AckMsg&){ }
}
