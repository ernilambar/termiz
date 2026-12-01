//go:build darwin

// Package appearance switches the app's native chrome between the light and
// dark system appearances.
//
// Wails' runtime theme setters are no-ops on macOS in v2.17, so the window,
// menus and alerts would otherwise keep the appearance they launched with.
package appearance

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit

#import <AppKit/AppKit.h>
#import <dispatch/dispatch.h>

static void termizSetAppearance(int light) {
    dispatch_async(dispatch_get_main_queue(), ^{
        NSAppearanceName name = light ? NSAppearanceNameAqua : NSAppearanceNameDarkAqua;
        NSAppearance *appearance = [NSAppearance appearanceNamed:name];
        // Wails sets an explicit appearance on the main window, which wins
        // over the application's default, so update the windows as well.
        [NSApp setAppearance:appearance];
        for (NSWindow *window in [NSApp windows]) {
            [window setAppearance:appearance];
        }
    });
}
*/
import "C"

// Set switches to the light appearance when light is true, else dark. It is
// safe to call from any goroutine and never blocks the caller.
func Set(light bool) {
	value := C.int(0)
	if light {
		value = 1
	}
	C.termizSetAppearance(value)
}
