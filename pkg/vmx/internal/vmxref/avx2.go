//go:build vmxref && vmxrefavx2

package vmxref

// #cgo CXXFLAGS: -mavx2 -mbmi -mbmi2 -mlzcnt
import "C"

// avx2Built is whether libvmx's AVX2 path is in this build.
const avx2Built = true
