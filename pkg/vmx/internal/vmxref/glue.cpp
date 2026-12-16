//go:build vmxref

#include "prelude.h"
#include "vmxcodec.h"
#include "glue.h"

extern "C" {

void* vmxref_create(int width, int height, int profile, int colorSpace) {
	VMX_SIZE size = {width, height};
	return VMX_Create(size, (VMX_PROFILE)profile, (VMX_COLORSPACE)colorSpace);
}
void vmxref_destroy(void* p) { VMX_Destroy((VMX_INSTANCE*)p); }
int vmxref_avx2(void* p) { return ((VMX_INSTANCE*)p)->avx2; }
void vmxref_avx2_off(void* p) { ((VMX_INSTANCE*)p)->avx2 = 0; }
void vmxref_quality_set(void* p, int q) { VMX_SetQuality((VMX_INSTANCE*)p, q); }
int vmxref_quality(void* p) { return VMX_GetQuality((VMX_INSTANCE*)p); }
void vmxref_threads_set(void* p, int n) { VMX_SetThreads((VMX_INSTANCE*)p, n); }
void vmxref_params(void* p, int* a, int* b, int* c, int* d) { VMX_GetEncodingParameters((VMX_INSTANCE*)p, a, b, c, d); }
int vmxref_encode(void* p, int format, unsigned char* src, int stride) {
	VMX_INSTANCE* in = (VMX_INSTANCE*)p;
	switch (format) {
	case 0: return VMX_EncodeUYVY(in, src, stride, 0);
	case 1: return VMX_EncodeUYVA(in, src, stride, 0);
	case 2: return VMX_EncodeYUY2(in, src, stride, 0);
	case 3: return VMX_EncodeBGRA(in, src, stride, 0);
	default: return VMX_EncodeBGRX(in, src, stride, 0);
	}
}
int vmxref_decode(void* p, int format, int preview, unsigned char* dst, int stride) {
	VMX_INSTANCE* in = (VMX_INSTANCE*)p;
	if (preview) {
		switch (format) {
		case 0: return VMX_DecodePreviewUYVY(in, dst, stride);
		case 1: return VMX_DecodePreviewUYVA(in, dst, stride);
		case 2: return VMX_DecodePreviewYUY2(in, dst, stride);
		case 3: return VMX_DecodePreviewBGRA(in, dst, stride);
		default: return VMX_DecodePreviewBGRX(in, dst, stride);
		}
	}
	switch (format) {
	case 0: return VMX_DecodeUYVY(in, dst, stride);
	case 1: return VMX_DecodeUYVA(in, dst, stride);
	case 2: return VMX_DecodeYUY2(in, dst, stride);
	case 3: return VMX_DecodeBGRA(in, dst, stride);
	default: return VMX_DecodeBGRX(in, dst, stride);
	}
}
int vmxref_save(void* p, unsigned char* dst, int max) { return VMX_SaveTo((VMX_INSTANCE*)p, dst, max); }
int vmxref_load(void* p, unsigned char* src, int n) { return VMX_LoadFrom((VMX_INSTANCE*)p, src, n); }
int vmxref_preview_length(void* p) { return VMX_GetEncodedPreviewLength((VMX_INSTANCE*)p); }

}
