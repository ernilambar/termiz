//go:build darwin

// Package about exposes the native macOS About panel and the application
// visibility actions used by the app menu.
package about

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit

#import <AppKit/AppKit.h>
#import <dispatch/dispatch.h>
#import <stdlib.h>
#import <string.h>

static void dispatchMain(dispatch_block_t block) {
	dispatch_async(dispatch_get_main_queue(), block);
}

static NSAttributedString *aboutText(NSString *text, NSFont *font) {
	return [[[NSAttributedString alloc] initWithString:text
	                                       attributes:@{NSFontAttributeName: font}] autorelease];
}

static void appendLinkLine(NSMutableAttributedString *credits,
                           NSString *label,
                           NSString *urlString,
                           NSFont *font,
                           BOOL firstLine) {
	if (!firstLine) {
		[credits appendAttributedString:aboutText(@"\n", font)];
	}
	[credits appendAttributedString:aboutText([label stringByAppendingString:@": "], font)];
	NSRange range = NSMakeRange(credits.length, urlString.length);
	[credits appendAttributedString:aboutText(urlString, font)];
	[credits addAttribute:NSLinkAttributeName
	                value:[NSURL URLWithString:urlString]
	                range:range];
}

void aboutShow(const char *repo, const char *author) {
	char *repoCopy = repo != NULL ? strdup(repo) : NULL;
	char *authorCopy = author != NULL ? strdup(author) : NULL;
	dispatchMain(^{
		NSString *repoURL = repoCopy != NULL ? [NSString stringWithUTF8String:repoCopy] : nil;
		NSString *authorURL = authorCopy != NULL ? [NSString stringWithUTF8String:authorCopy] : nil;
		free(repoCopy);
		free(authorCopy);
		NSBundle *bundle = [NSBundle mainBundle];
		NSString *name = [bundle objectForInfoDictionaryKey:@"CFBundleName"];
		NSString *version = [bundle objectForInfoDictionaryKey:@"CFBundleShortVersionString"];
		NSMutableDictionary *options = [NSMutableDictionary dictionary];
		if (name != nil) options[NSAboutPanelOptionApplicationName] = name;
		if (version != nil) options[NSAboutPanelOptionApplicationVersion] = version;
		options[NSAboutPanelOptionVersion] = @"";
		options[NSAboutPanelOptionApplicationIcon] = [NSApp applicationIconImage];

		NSMutableAttributedString *credits = [[[NSMutableAttributedString alloc] init] autorelease];
		NSFont *font = [NSFont systemFontOfSize:[NSFont smallSystemFontSize]];
		BOOL firstLine = YES;
		if (repoURL.length > 0) {
			appendLinkLine(credits, @"Repository", repoURL, font, firstLine);
			firstLine = NO;
		}
		if (authorURL.length > 0) {
			appendLinkLine(credits, @"Author", authorURL, font, firstLine);
		}
		if (credits.length > 0) options[NSAboutPanelOptionCredits] = credits;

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

import "unsafe"

// Show opens the standard About panel, which centers the app icon, name,
// version and clickable repository and author URLs.
func Show(repoURL, authorURL string) {
	cRepo := C.CString(repoURL)
	defer C.free(unsafe.Pointer(cRepo))
	cAuthor := C.CString(authorURL)
	defer C.free(unsafe.Pointer(cAuthor))
	C.aboutShow(cRepo, cAuthor)
}

// Hide hides the application.
func Hide() { C.aboutHide() }

// HideOthers hides every other application.
func HideOthers() { C.aboutHideOthers() }

// ShowAll reveals every hidden application.
func ShowAll() { C.aboutShowAll() }
