// Included before each libvmx source. gcc has no __declspec, which libvmx
// spells its table alignment with. libvmx's official build passes -mlzcnt,
// which a CPU before Haswell runs as BSR and so gets wrong; these count in
// plain code instead, so libvmx runs right on any x86-64 with SSE4.1.
#include <x86intrin.h>
#include <thread>
#include <queue>
#include <mutex>
#include <condition_variable>
#include <functional>
#include <chrono>
#include <iostream>
#include <fstream>
#include <cstring>
#define __declspec(x) vmxref_declspec_##x
#define vmxref_declspec_align(n) __attribute__((aligned(n)))
static inline unsigned long long vmxref_lzcnt64(unsigned long long x) { return x ? __builtin_clzll(x) : 64; }
static inline unsigned long long vmxref_tzcnt64(unsigned long long x) { return x ? __builtin_ctzll(x) : 64; }
#define __lzcnt64 vmxref_lzcnt64
#define _tzcnt_u64 vmxref_tzcnt64
