package wintray

// Menu is what the tray icon can do. The functions run on the tray thread.
type Menu struct {
	Open     func()
	Quit     func() // called before the icon goes away
	Lock     func()
	Unlocked func() bool
	// Info returns the summary, one menu line per element, in Portuguese or
	// English. A line starting with a tab goes into a submenu of the previous one.
	Info     func(portuguese bool) []string
	Password func() string // new random password for the clipboard
}
