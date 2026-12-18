//go:build darwin && cgo

// System audio through ScreenCaptureKit (macOS 13+) and the default input
// through an AudioQueue. Both hand Go each buffer with its format, and Go
// converts it (convert.go).
//
// ScreenCaptureKit is opened with dlopen and its classes found by name, not
// linked. Linked, a binary would fail to start at all on macOS 12, which Go
// still supports, rather than only the capture failing there. cgo also does
// not accept -weak_framework.

#import <Foundation/Foundation.h>
#import <AudioToolbox/AudioToolbox.h>
#import <CoreGraphics/CoreGraphics.h>
#import <CoreMedia/CoreMedia.h>
#import <ScreenCaptureKit/ScreenCaptureKit.h>
#include <dlfcn.h>
#include <stdlib.h>
#include <string.h>

#include "capture_darwin.h"
#include "_cgo_export.h"

static void *errorSet(char **err, NSString *msg) {
	*err = strdup(msg.UTF8String);
	return NULL;
}

API_AVAILABLE(macos(13.0))
@interface AudiocapScreenOutput : NSObject <SCStreamOutput, SCStreamDelegate>
@property(nonatomic) uintptr_t captureID;
@property(atomic) BOOL stopped;
@property(nonatomic, strong) SCStream *stream;
@property(nonatomic, strong) dispatch_queue_t queue;
@end

@implementation AudiocapScreenOutput

- (void)stream:(SCStream *)stream didOutputSampleBuffer:(CMSampleBufferRef)sampleBuffer ofType:(SCStreamOutputType)type {
	// The screen frames are asked for at 1 fps and 2x2 pixels, and dropped.
	if (type != SCStreamOutputTypeAudio || self.stopped || !CMSampleBufferDataIsReady(sampleBuffer)) {
		return;
	}
	const AudioStreamBasicDescription *format =
		CMAudioFormatDescriptionGetStreamBasicDescription(CMSampleBufferGetFormatDescription(sampleBuffer));
	if (format == NULL) {
		return;
	}
	size_t size = 0;
	uint32_t flags = kCMSampleBufferFlag_AudioBufferList_Assure16ByteAlignment;
	if (CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer(sampleBuffer, &size, NULL, 0, NULL, NULL, flags, NULL) != noErr) {
		return;
	}
	AudioBufferList *list = malloc(size);
	CMBlockBufferRef block = NULL;
	if (CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer(sampleBuffer, NULL, list, size, NULL, NULL, flags, &block) == noErr) {
		if (audiocapDarwinBuffers(self.captureID, (void *)format, list) != 0) {
			self.stopped = YES;
		}
	}
	if (block != NULL) {
		CFRelease(block);
	}
	free(list);
}

- (void)stream:(SCStream *)stream didStopWithError:(NSError *)error {
	self.stopped = YES;
	NSLog(@"audiocap: ScreenCaptureKit stopped: %@", error.localizedDescription);
}

@end

void *audiocap_screen_start(uintptr_t id, char **err) {
	if (@available(macOS 13.0, *)) {
		if (dlopen("/System/Library/Frameworks/ScreenCaptureKit.framework/ScreenCaptureKit", RTLD_LAZY) == NULL) {
			return errorSet(err, @"cannot load ScreenCaptureKit");
		}
		Class contentClass = NSClassFromString(@"SCShareableContent");
		Class filterClass = NSClassFromString(@"SCContentFilter");
		Class configClass = NSClassFromString(@"SCStreamConfiguration");
		Class streamClass = NSClassFromString(@"SCStream");
		if (!contentClass || !filterClass || !configClass || !streamClass) {
			return errorSet(err, @"ScreenCaptureKit classes not found");
		}
		// A command-line process has no window server connection until
		// something asks for one, and SCShareableContent asserts on that.
		(void)CGMainDisplayID();

		dispatch_semaphore_t done = dispatch_semaphore_create(0);
		__block SCShareableContent *content = nil;
		__block NSError *contentErr = nil;
		[contentClass getShareableContentExcludingDesktopWindows:NO
		                                     onScreenWindowsOnly:YES
		                                       completionHandler:^(SCShareableContent *c, NSError *e) {
			content = c;
			contentErr = e;
			dispatch_semaphore_signal(done);
		}];
		if (dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, 10 * NSEC_PER_SEC)) != 0) {
			return errorSet(err, @"ScreenCaptureKit did not list the displays within 10 s");
		}
		if (content == nil) {
			return errorSet(err, [NSString stringWithFormat:@"ScreenCaptureKit: %@ (allow Screen Recording for this terminal in "
			                                                @"System Settings > Privacy & Security, then restart it)",
			                                                contentErr.localizedDescription]);
		}
		SCDisplay *display = content.displays.firstObject;
		if (display == nil) {
			return errorSet(err, @"ScreenCaptureKit found no display, and a stream needs one even for audio alone");
		}

		SCContentFilter *filter = [[filterClass alloc] initWithDisplay:display excludingWindows:@[]];
		SCStreamConfiguration *config = [[configClass alloc] init];
		config.capturesAudio = YES;
		config.sampleRate = 48000;
		config.channelCount = 2;
		config.excludesCurrentProcessAudio = NO;
		config.width = 2;
		config.height = 2;
		config.minimumFrameInterval = CMTimeMake(1, 1);
		config.showsCursor = NO;

		AudiocapScreenOutput *output = [[AudiocapScreenOutput alloc] init];
		output.captureID = id;
		output.queue = dispatch_queue_create("chaosrack.audiocap", DISPATCH_QUEUE_SERIAL);
		output.stream = [[streamClass alloc] initWithFilter:filter configuration:config delegate:output];
		NSError *addErr = nil;
		if (![output.stream addStreamOutput:output type:SCStreamOutputTypeAudio sampleHandlerQueue:output.queue error:&addErr]) {
			return errorSet(err, [NSString stringWithFormat:@"SCStream addStreamOutput(audio): %@", addErr.localizedDescription]);
		}
		// Taken and dropped, so the stream does not log a missing output for
		// every frame.
		[output.stream addStreamOutput:output type:SCStreamOutputTypeScreen sampleHandlerQueue:output.queue error:nil];

		__block NSError *startErr = nil;
		[output.stream startCaptureWithCompletionHandler:^(NSError *e) {
			startErr = e;
			dispatch_semaphore_signal(done);
		}];
		if (dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, 10 * NSEC_PER_SEC)) != 0) {
			return errorSet(err, @"ScreenCaptureKit did not start within 10 s");
		}
		if (startErr != nil) {
			return errorSet(err, [NSString stringWithFormat:@"SCStream startCapture: %@", startErr.localizedDescription]);
		}
		return (__bridge_retained void *)output;
	}
	return errorSet(err, @"system audio capture needs macOS 13 or later (ScreenCaptureKit)");
}

void audiocap_screen_stop(void *session) {
	if (@available(macOS 13.0, *)) {
		AudiocapScreenOutput *output = (__bridge_transfer AudiocapScreenOutput *)session;
		output.stopped = YES;
		dispatch_semaphore_t done = dispatch_semaphore_create(0);
		[output.stream stopCaptureWithCompletionHandler:^(NSError *e) {
			dispatch_semaphore_signal(done);
		}];
		dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, 5 * NSEC_PER_SEC));
		// Wait out a buffer already on the queue, so none reaches Go after
		// this returns.
		dispatch_sync(output.queue, ^{
		});
	}
}

typedef struct {
	AudioQueueRef queue;
	AudioStreamBasicDescription format;
	uintptr_t captureID;
	volatile int stopped;
} audiocapQueue;

static void queueInput(void *user, AudioQueueRef queue, AudioQueueBufferRef buffer, const AudioTimeStamp *start,
                       UInt32 packets, const AudioStreamPacketDescription *descriptions) {
	audiocapQueue *q = user;
	if (q->stopped) {
		return;
	}
	if (buffer->mAudioDataByteSize > 0) {
		AudioBufferList list;
		list.mNumberBuffers = 1;
		list.mBuffers[0].mNumberChannels = q->format.mChannelsPerFrame;
		list.mBuffers[0].mDataByteSize = buffer->mAudioDataByteSize;
		list.mBuffers[0].mData = buffer->mAudioData;
		if (audiocapDarwinBuffers(q->captureID, &q->format, &list) != 0) {
			q->stopped = 1;
			return;
		}
	}
	AudioQueueEnqueueBuffer(queue, buffer, 0, NULL);
}

void *audiocap_queue_start(uintptr_t id, int rate, int channels, double latency, char **err) {
	audiocapQueue *q = calloc(1, sizeof(*q));
	q->captureID = id;
	// Asked for in the target format; the queue converts from the device.
	q->format.mSampleRate = rate;
	q->format.mFormatID = kAudioFormatLinearPCM;
	q->format.mFormatFlags = kAudioFormatFlagIsFloat | kAudioFormatFlagIsPacked;
	q->format.mBitsPerChannel = 32;
	q->format.mChannelsPerFrame = channels;
	q->format.mBytesPerFrame = 4 * channels;
	q->format.mFramesPerPacket = 1;
	q->format.mBytesPerPacket = 4 * channels;

	OSStatus st = AudioQueueNewInput(&q->format, queueInput, q, NULL, NULL, 0, &q->queue);
	if (st != noErr) {
		free(q);
		return errorSet(err, [NSString stringWithFormat:@"AudioQueueNewInput: OSStatus %d (is there an input device?)", (int)st]);
	}
	if (latency < 0.01) {
		latency = 0.02;
	}
	UInt32 bytes = (UInt32)(latency * rate) * q->format.mBytesPerFrame;
	for (int i = 0; i < 3; i++) {
		AudioQueueBufferRef buffer;
		if ((st = AudioQueueAllocateBuffer(q->queue, bytes, &buffer)) != noErr ||
		    (st = AudioQueueEnqueueBuffer(q->queue, buffer, 0, NULL)) != noErr) {
			AudioQueueDispose(q->queue, true);
			free(q);
			return errorSet(err, [NSString stringWithFormat:@"AudioQueue buffers: OSStatus %d", (int)st]);
		}
	}
	if ((st = AudioQueueStart(q->queue, NULL)) != noErr) {
		AudioQueueDispose(q->queue, true);
		free(q);
		return errorSet(err, [NSString stringWithFormat:@"AudioQueueStart: OSStatus %d", (int)st]);
	}
	return q;
}

void audiocap_queue_stop(void *session) {
	audiocapQueue *q = session;
	q->stopped = 1;
	// Immediate, so it returns only once the callbacks have stopped.
	AudioQueueStop(q->queue, true);
	AudioQueueDispose(q->queue, true);
	free(q);
}
