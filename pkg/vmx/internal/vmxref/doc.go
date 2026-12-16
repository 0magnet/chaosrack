// Package vmxref binds libvmx, the C++ VMX codec, for checking package vmx
// against it. It builds only with the vmxref tag, cgo and a C++ compiler,
// with CGO_CXXFLAGS=-I<libvmx>/src, and never in a normal build:
//
//	CGO_CXXFLAGS=-I$HOME/libvmx/src go test -tags vmxref ./pkg/vmx/
package vmxref
