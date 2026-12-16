//go:build vmxref && vmxrefavx2

// libvmx's src/vmxcodec_avx2.cpp, with the vmxrefavx2 tag on a CPU with
// AVX2 and BMI2 (avx2.go adds -mavx2 to every file).
#include "prelude.h"
#include "vmxcodec_avx2.cpp"
