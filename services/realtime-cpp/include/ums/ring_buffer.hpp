#pragma once
#include <atomic>
#include <array>
#include <cstdint>
#include <optional>
namespace ums {
template<typename T, std::size_t N>
class RingBuffer {
  static_assert((N & (N-1))==0, "N must be power of two");
  std::array<T,N> buf_{}; std::atomic<std::size_t> head_{0}, tail_{0};
public:
  bool push(const T& v){ auto h=head_.load(std::memory_order_relaxed); auto t=tail_.load(std::memory_order_acquire); if(h-t>=N) return false; buf_[h & (N-1)]=v; head_.store(h+1, std::memory_order_release); return true; }
  std::optional<T> pop(){ auto t=tail_.load(std::memory_order_relaxed); auto h=head_.load(std::memory_order_acquire); if(t>=h) return std::nullopt; T v=buf_[t & (N-1)]; tail_.store(t+1, std::memory_order_release); return v; }
  bool empty() const { return head_.load()==tail_.load(); }
};
}
