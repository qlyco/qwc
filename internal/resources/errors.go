package resources

const (
	ErrUnknownCommand     = "Unknown command %q. Run qwc help to see the commands."
	ErrNotQWCSite         = "%w\nThis is not a valid qwc site. Run qwc init first."
	ErrUnexpectedArgument = "Unexpected argument %q."
	ErrInvalidPort        = "Port %d is not valid. Use a number from 1 to 65535."
)
