package resources

const (
	WildcardMarker        = "*"
	RecursiveMarker       = "**"
	RecursiveFolderMarker = "**/"
	FolderPatternMarker   = "/"
)

const (
	PatternExpressionFormat   = "^%s$"
	StaticPatternKeyFormat    = "%s/%s"
	WildcardExpression        = "[^/]*"
	RecursiveExpression       = ".*"
	RecursiveFolderExpression = "(?:.*/)?"
)
