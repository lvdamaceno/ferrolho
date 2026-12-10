#import <Cocoa/Cocoa.h>

extern void goFerrolhoReopen(void);

@interface FerrolhoDelegate : NSObject <NSApplicationDelegate>
@end

@implementation FerrolhoDelegate
- (BOOL)applicationShouldHandleReopen:(NSApplication *)sender hasVisibleWindows:(BOOL)flag {
	goFerrolhoReopen();
	return NO;
}
- (void)openFerrolho:(id)sender { goFerrolhoReopen(); }
@end

static FerrolhoDelegate *delegate;

void ferrolhoRunApp(void) {
	@autoreleasepool {
		NSApplication *app = [NSApplication sharedApplication];
		[app setActivationPolicy:NSApplicationActivationPolicyRegular];
		delegate = [FerrolhoDelegate new];
		app.delegate = delegate;

		// Minimal menu bar: Open Ferrolho / Quit Ferrolho (Cmd+Q).
		NSMenu *bar = [NSMenu new];
		NSMenuItem *appItem = [NSMenuItem new];
		[bar addItem:appItem];
		NSMenu *appMenu = [NSMenu new];
		NSMenuItem *open = [[NSMenuItem alloc] initWithTitle:@"Abrir o Ferrolho" action:@selector(openFerrolho:) keyEquivalent:@"o"];
		open.target = delegate;
		[appMenu addItem:open];
		[appMenu addItem:[NSMenuItem separatorItem]];
		[appMenu addItem:[[NSMenuItem alloc] initWithTitle:@"Sair do Ferrolho" action:@selector(terminate:) keyEquivalent:@"q"]];
		appItem.submenu = appMenu;
		app.mainMenu = bar;

		[app run];
	}
}

void ferrolhoQuitApp(void) {
	dispatch_async(dispatch_get_main_queue(), ^{ [NSApp terminate:nil]; });
}
