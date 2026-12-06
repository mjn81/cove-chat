//go:build darwin && cgo

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#import <objc/runtime.h>

extern void coveTerminateRequested(void);

// Replacement for the Wails app delegate's applicationShouldTerminate:. The stock one forwards every terminate
// request (Dock > Quit, Cmd+Q, log out) to the same "close" message as the red button and then cancels, which our
// OnBeforeClose turns into "hide to the Dock". Here the request is reported to Go as a deliberate quit instead.
static NSApplicationTerminateReply coveShouldTerminate(id self, SEL _cmd, NSApplication *sender) {
    coveTerminateRequested();
    return NSTerminateCancel; // Go shuts the app down itself, through Wails, so OnShutdown still runs.
}

static void coveInstallTerminateHook(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        id delegate = [NSApp delegate];
        if (delegate == nil) {
            return;
        }
        Class cls = [delegate class];
        SEL sel = @selector(applicationShouldTerminate:);
        if (class_getInstanceMethod(cls, sel) != NULL) {
            method_setImplementation(class_getInstanceMethod(cls, sel), (IMP)coveShouldTerminate);
        } else {
            class_addMethod(cls, sel, (IMP)coveShouldTerminate, "Q@:@");
        }
    });
}
*/
import "C"

import "sync/atomic"

var terminateApp atomic.Pointer[App]

// installTerminateHook makes Dock > Quit and every other macOS terminate request quit the app for real. Call it once
// the Wails runtime is up (the app delegate exists by then).
func installTerminateHook(a *App) {
	terminateApp.Store(a)
	C.coveInstallTerminateHook()
}

//export coveTerminateRequested
func coveTerminateRequested() {
	if a := terminateApp.Load(); a != nil {
		a.requestQuit()
	}
}
