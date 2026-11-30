//go:build darwin

// Package about exposes the native macOS About panel and the application
// visibility actions used by the app menu.
package about

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit

#import <AppKit/AppKit.h>
#import <dispatch/dispatch.h>

static void dispatchMain(dispatch_block_t block) {
	dispatch_async(dispatch_get_main_queue(), block);
}

void aboutShow(void) {
	dispatchMain(^{
		NSBundle *bundle = [NSBundle mainBundle];
		NSString *name = [bundle objectForInfoDictionaryKey:@"CFBundleName"];
		NSString *version = [bundle objectForInfoDictionaryKey:@"CFBundleShortVersionString"];
		NSMutableDictionary *options = [NSMutableDictionary dictionary];
		if (name != nil) options[NSAboutPanelOptionApplicationName] = name;
		if (version != nil) options[NSAboutPanelOptionApplicationVersion] = version;
		options[NSAboutPanelOptionVersion] = @"";
		options[NSAboutPanelOptionApplicationIcon] = [NSApp applicationIconImage];

		[NSApp orderFrontStandardAboutPanelWithOptions:options];
	});
}

void aboutHide(void) {
	dispatchMain(^{ [NSApp hide:nil]; });
}

void aboutHideOthers(void) {
	dispatchMain(^{ [NSApp hideOtherApplications:nil]; });
}

void aboutShowAll(void) {
	dispatchMain(^{ [NSApp unhideAllApplications:nil]; });
}
*/
import "C"

// Show opens the standard About panel, which centers the app icon, name,
// version and copyright.
func Show() { C.aboutShow() }

// Hide hides the application.
func Hide() { C.aboutHide() }

// HideOthers hides every other application.
func HideOthers() { C.aboutHideOthers() }

// ShowAll reveals every hidden application.
func ShowAll() { C.aboutShowAll() }
