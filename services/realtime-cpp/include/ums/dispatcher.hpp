#pragma once
#include "ums/ring_buffer.hpp"
#include <string>
#include <chrono>
#include <functional>
namespace ums {
struct CommandMsg { std::string command_id; std::string device_id; int sequence_id=0; int timeout_sec=60; int max_retries=5; int retry_count=0; std::string policy_version; std::chrono::steady_clock::time_point expires_at; };
struct AckMsg { std::string command_id; std::string device_id; int sequence_id=0; std::string status; std::string error_code; };
class CommandDispatcher {
public:
  using SendFn = std::function<bool(const CommandMsg&)>;
  explicit CommandDispatcher(SendFn send): send_(std::move(send)) {}
  bool enqueue(const CommandMsg& c){ return queue_.push(c); }
  void drain();
  void handleAck(const AckMsg& ack);
  std::size_t pending() const { return queue_.empty()?0:1; }
private:
  RingBuffer<CommandMsg,1024> queue_; SendFn send_;
  static long backoffMs(int retry);
};
class Watchdog {
public:
  explicit Watchdog(std::chrono::milliseconds timeout): timeout_(timeout), last_(std::chrono::steady_clock::now()) {}
  void heartbeat(){ last_=std::chrono::steady_clock::now(); }
  bool expired() const { return std::chrono::steady_clock::now()-last_ > timeout_; }
private: std::chrono::milliseconds timeout_; std::chrono::steady_clock::time_point last_;
};
}
