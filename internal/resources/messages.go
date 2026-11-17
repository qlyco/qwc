package resources

const (
	UsageText = `qwc builds a static site from the current folder.

Usage:
	qwc init                          initialize a new qwc site in the current folder
	qwc build [--url URL]             build the qwc site into output/
	qwc serve [--port N] [--url URL]  build the qwc site and serve it on localhost for testing
	qwc version                       print the qwc version
	qwc help                          print this help section`

	InitDoneMessage   = "qwc site initialized. Add pages to content/ and run qwc build."
	BuildDoneFormat   = "Built %d files in %s.\n"
	ServeStartFormat  = "Serving %s\nType r and press Enter to rebuild the site. Press Ctrl+C to stop.\n"
	RebuildStartText  = "Rebuilding..."
	BuildFailedFormat = "Build failed: %v\n"
	InputFailedFormat = "Could not read the terminal: %v\n"
)
