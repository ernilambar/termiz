//go:build darwin

// Package dialog shows native macOS alerts from any goroutine.
//
// Wails runs OnBeforeClose and menu callbacks off the main thread, where
// NSAlert's runModal is unsafe, so every dialog is dispatched to the main
// queue and the caller blocks until it is dismissed.
package dialog

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit

#import <AppKit/AppKit.h>
#import <dispatch/dispatch.h>

static bool termizAlert(const char *title, const char *message, const char *primary, const char *secondary) {
    __block bool confirmed = false;
    void (^show)(void) = ^{
        @autoreleasepool {
            NSAlert *alert = [[NSAlert alloc] init];
            [alert setAlertStyle:NSAlertStyleWarning];
            if (title != NULL) {
                [alert setMessageText:[NSString stringWithUTF8String:title]];
            }
            if (message != NULL) {
                [alert setInformativeText:[NSString stringWithUTF8String:message]];
            }
            [alert addButtonWithTitle:[NSString stringWithUTF8String:primary]];
            if (secondary != NULL) {
                [alert addButtonWithTitle:[NSString stringWithUTF8String:secondary]];
            }
            confirmed = [alert runModal] == NSAlertFirstButtonReturn;
        }
    };

    if ([NSThread isMainThread]) {
        show();
    } else {
        dispatch_sync(dispatch_get_main_queue(), show);
    }
    return confirmed;
}
*/
import "C"

import "unsafe"

// Confirm shows a two-button alert and reports whether the primary button was
// chosen. It blocks the calling goroutine, never the main thread's run loop.
func Confirm(title, message, confirmLabel, cancelLabel string) bool {
	return show(title, message, confirmLabel, cancelLabel)
}

// Alert shows an informational alert with a single OK button.
func Alert(title, message string) {
	show(title, message, "OK", "")
}

func show(title, message, primary, secondary string) bool {
	cTitle := C.CString(title)
	defer C.free(unsafe.Pointer(cTitle))
	cMessage := C.CString(message)
	defer C.free(unsafe.Pointer(cMessage))
	cPrimary := C.CString(primary)
	defer C.free(unsafe.Pointer(cPrimary))

	var cSecondary *C.char
	if secondary != "" {
		cSecondary = C.CString(secondary)
		defer C.free(unsafe.Pointer(cSecondary))
	}

	return bool(C.termizAlert(cTitle, cMessage, cPrimary, cSecondary))
}
