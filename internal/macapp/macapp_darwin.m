#import <Cocoa/Cocoa.h>
#include <stdlib.h>

extern void goFerrolhoReopen(void);
extern void goFerrolhoLock(void);
extern int goFerrolhoUnlocked(void);
extern char *goFerrolhoInfo(void);
extern char *goFerrolhoPassword(void);

// A copied password is removed from the clipboard after this many seconds.
static const NSTimeInterval kClipboardSeconds = 45;

static NSString *takeString(char *c) {
	NSString *s = c ? [NSString stringWithUTF8String:c] : nil;
	free(c);
	return s ?: @"";
}

// The logo's tower (assets/icon.svg, same coordinates), drawn in one colour so
// macOS can tint it: solid when locked, outline when the vault is open.
static NSImage *towerImage(BOOL unlocked) {
	NSImage *image = [NSImage imageWithSize:NSMakeSize(18, 18) flipped:YES drawingHandler:^BOOL(NSRect rect) {
		NSAffineTransform *fit = [NSAffineTransform transform];
		[fit scaleBy:rect.size.width / 90];
		[fit translateXBy:-19 yBy:-16];
		[fit concat];
		[NSColor.blackColor set];

		NSBezierPath *tower = [NSBezierPath bezierPath];
		const NSPoint outline[] = {{32, 29}, {48, 23}, {48, 33}, {56, 30}, {56, 22}, {64, 19}, {72, 22}, {72, 30},
			{80, 33}, {80, 23}, {96, 29}, {96, 46}, {87, 55}, {96, 96}, {64, 87}, {32, 96}, {41, 55}, {32, 46}};
		[tower appendBezierPathWithPoints:(NSPoint *)outline count:sizeof(outline) / sizeof(outline[0])];
		[tower closePath];

		// Keyhole, a bit larger than in the logo so it survives at 18 points.
		NSBezierPath *keyhole = [NSBezierPath bezierPath];
		[keyhole appendBezierPathWithArcWithCenter:NSMakePoint(64, 62) radius:10.5 startAngle:125 endAngle:55];
		[keyhole lineToPoint:NSMakePoint(73, 83)];
		[keyhole lineToPoint:NSMakePoint(55, 83)];
		[keyhole closePath];

		if (unlocked) {
			tower.lineWidth = 6;
			tower.lineJoinStyle = NSLineJoinStyleRound;
			[tower stroke];
			[keyhole fill];
		} else {
			[tower appendBezierPath:keyhole];
			tower.windingRule = NSWindingRuleEvenOdd; // the keyhole is a hole
			[tower fill];
		}

		NSBezierPath *ground = [NSBezierPath bezierPath];
		[ground moveToPoint:NSMakePoint(21, 105)];
		[ground curveToPoint:NSMakePoint(107, 105) controlPoint1:NSMakePoint(50, 89) controlPoint2:NSMakePoint(78, 89)];
		ground.lineWidth = 6;
		ground.lineCapStyle = NSLineCapStyleRound;
		[ground stroke];
		return YES;
	}];
	image.template = YES;
	return image;
}

@interface FerrolhoDelegate : NSObject <NSApplicationDelegate, NSMenuDelegate>
@property(strong) NSStatusItem *status;
@property NSInteger copied; // pasteboard change count of our password, 0 = none
@property int shown;        // icon state on screen: -1 unset, 0 locked, 1 unlocked
@end

@implementation FerrolhoDelegate
- (void)refreshIcon {
	int open = goFerrolhoUnlocked();
	if (open == self.shown) return;
	self.shown = open;
	NSStatusBarButton *button = self.status.button;
	NSString *label = open ? @"Ferrolho: cofre aberto" : @"Ferrolho: cofre travado";
	button.toolTip = label;
	button.image = towerImage(open);
	button.image.accessibilityDescription = label;
}

- (NSMenuItem *)add:(NSMenu *)menu title:(NSString *)title action:(SEL)action {
	NSMenuItem *item = [[NSMenuItem alloc] initWithTitle:title action:action keyEquivalent:@""];
	item.target = self;
	item.enabled = action != nil;
	[menu addItem:item];
	return item;
}

// Rebuilt every time it opens, so the numbers are always current.
- (void)menuNeedsUpdate:(NSMenu *)menu {
	[menu removeAllItems];
	int open = goFerrolhoUnlocked();
	[self add:menu title:(open ? @"Cofre aberto" : @"Cofre travado") action:nil];
	NSMenuItem *parent = nil;
	for (NSString *line in [takeString(goFerrolhoInfo()) componentsSeparatedByString:@"\n"]) {
		if (line.length == 0) continue;
		if ([line hasPrefix:@"\t"] && parent) {
			if (!parent.submenu) {
				parent.submenu = [NSMenu new];
				parent.submenu.autoenablesItems = NO;
				parent.action = nil;
				parent.enabled = YES;
			}
			[self add:parent.submenu title:[line substringFromIndex:1] action:@selector(openFerrolho:)];
		} else {
			parent = [self add:menu title:line action:@selector(openFerrolho:)];
		}
	}
	[menu addItem:[NSMenuItem separatorItem]];
	[self add:menu title:@"Abrir o Ferrolho" action:@selector(openFerrolho:)];
	[self add:menu title:@"Travar agora" action:(open ? @selector(lockFerrolho:) : nil)];
	[self add:menu title:@"Gerar senha e copiar" action:@selector(copyPassword:)];
	[menu addItem:[NSMenuItem separatorItem]];
	[self add:menu title:@"Sair do Ferrolho" action:@selector(quitFerrolho:)];
}

- (void)lockFerrolho:(id)sender {
	goFerrolhoLock();
	[self refreshIcon];
}

- (void)copyPassword:(id)sender {
	NSString *password = takeString(goFerrolhoPassword());
	if (password.length == 0) return;
	NSPasteboard *board = [NSPasteboard generalPasteboard];
	// The "concealed" type asks clipboard managers not to keep the value.
	NSString *concealed = @"org.nspasteboard.ConcealedType";
	[board declareTypes:@[ NSPasteboardTypeString, concealed ] owner:nil];
	[board setString:password forType:NSPasteboardTypeString];
	[board setString:@"" forType:concealed];
	self.copied = board.changeCount;
	NSInteger mine = self.copied;
	dispatch_after(dispatch_time(DISPATCH_TIME_NOW, (int64_t)(kClipboardSeconds * NSEC_PER_SEC)), dispatch_get_main_queue(), ^{
		if (self.copied == mine) [self clearClipboard];
	});
}

// Only clears what we put there: anything copied afterwards stays.
- (void)clearClipboard {
	NSPasteboard *board = [NSPasteboard generalPasteboard];
	if (self.copied != 0 && board.changeCount == self.copied) [board clearContents];
	self.copied = 0;
}

- (void)applicationWillTerminate:(NSNotification *)note { [self clearClipboard]; }
- (void)quitFerrolho:(id)sender { [NSApp terminate:nil]; }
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

		// Menu bar icon (top right of the screen).
		delegate.shown = -1;
		delegate.status = [[NSStatusBar systemStatusBar] statusItemWithLength:NSSquareStatusItemLength];
		NSMenu *menu = [NSMenu new];
		menu.autoenablesItems = NO;
		menu.delegate = delegate;
		delegate.status.menu = menu;
		[delegate refreshIcon];
		NSTimer *timer = [NSTimer timerWithTimeInterval:2 repeats:YES block:^(NSTimer *t) { [delegate refreshIcon]; }];
		[[NSRunLoop mainRunLoop] addTimer:timer forMode:NSRunLoopCommonModes];

		[app run];
	}
}

void ferrolhoQuitApp(void) {
	dispatch_async(dispatch_get_main_queue(), ^{ [NSApp terminate:nil]; });
}
