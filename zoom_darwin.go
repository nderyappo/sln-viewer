//go:build darwin && cgo

package main

/*
#cgo CFLAGS: -x objective-c -fblocks
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

// slnMaximizeWindow gives the application's main window the screen's visible
// frame (the menu bar and Dock excluded). Viva has no portable "open maximized"
// on macOS, so the window is maximized once after it opens.
static void slnMaximizeWindow(void) {
	NSWindow *target = NSApp.mainWindow ?: NSApp.keyWindow;
	if (target == nil) {
		for (NSWindow *w in NSApp.windows) {
			if (w.isVisible && !w.isMiniaturized) { target = w; break; }
		}
	}
	if (target == nil) {
		return;
	}
	NSScreen *screen = target.screen ?: NSScreen.mainScreen;
	if (screen == nil) {
		return;
	}
	[target setFrame:screen.visibleFrame display:YES animate:NO];
}
*/
import "C"

func maximizeWindowDarwin() {
	C.slnMaximizeWindow()
}

func init() {
	maximizeMainWindow = maximizeWindowDarwin
}
