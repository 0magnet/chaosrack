// The macOS captures behind capture_darwin.go. Each start returns a session,
// or NULL with *err set to a message the caller frees.

#include <stdint.h>

void *audiocap_screen_start(uintptr_t id, char **err);
void audiocap_screen_stop(void *session);
void *audiocap_queue_start(uintptr_t id, int rate, int channels, double latency, char **err);
void audiocap_queue_stop(void *session);
