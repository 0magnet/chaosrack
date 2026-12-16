//go:build vmxref && !vmxrefavx2

// Without the vmxrefavx2 tag libvmx is built for SSE4.1 alone, and these
// stand in for its AVX2 path, which it then never takes (avx2 is cleared).
#include <cstdlib>
#include "vmxcodec.h"
void VMX_EncodePlaneInternal256(VMX_INSTANCE*, VMX_PLANE*, VMX_SLICE_SET*) { abort(); }
void VMX_EncodePlaneInternal256_16(VMX_INSTANCE*, VMX_PLANE*, VMX_SLICE_SET*) { abort(); }
void VMX_DecodePlaneInternal256(VMX_INSTANCE*, VMX_PLANE*, VMX_SLICE_SET*) { abort(); }
void VMX_DecodePlaneInternal256_16(VMX_INSTANCE*, VMX_PLANE*, VMX_SLICE_SET*) { abort(); }
