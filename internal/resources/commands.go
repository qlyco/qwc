package resources

const (
	CommandInit    = "init"
	CommandBuild   = "build"
	CommandServe   = "serve"
	CommandVersion = "version"
	CommandHelp    = "help"
	HelpShortFlag  = "-h"
	HelpLongFlag   = "--help"

	FlagURL      = "url"
	FlagURLHelp  = "address the site is built for, in place of the url in qwcconfig.json"
	FlagPort     = "port"
	FlagPortHelp = "port to serve the site on"
)
