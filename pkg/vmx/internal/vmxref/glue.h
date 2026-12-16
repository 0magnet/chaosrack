// The C face of glue.cpp, for cgo.
#ifdef __cplusplus
extern "C" {
#endif
void* vmxref_create(int width, int height, int profile, int colorSpace);
void vmxref_destroy(void* p);
int vmxref_avx2(void* p);
void vmxref_avx2_off(void* p);
void vmxref_quality_set(void* p, int q);
int vmxref_quality(void* p);
void vmxref_threads_set(void* p, int n);
void vmxref_params(void* p, int* a, int* b, int* c, int* d);
int vmxref_encode(void* p, int format, unsigned char* src, int stride);
int vmxref_decode(void* p, int format, int preview, unsigned char* dst, int stride);
int vmxref_save(void* p, unsigned char* dst, int max);
int vmxref_load(void* p, unsigned char* src, int n);
int vmxref_preview_length(void* p);
#ifdef __cplusplus
}
#endif
