package resources

const (
	StandardPluginPrefix = "std"
	DefaultLanguageTag   = "en"
)

const (
	DirPermission         = 0755
	FilePermission        = 0644
	PageSizeDefault       = 32
	SiteURLDefault        = "http://localhost:8080/"
	HTTPScheme            = "http"
	HTTPSScheme           = "https"
	CollectionSizeDefault = 320
)

const (
	SetTemplateName     = "set"
	ContentTemplateName = "content"
	ContentFunctionName = "pageContent"
	ContentTemplateText = "{{ " + ContentFunctionName + " }}"
)

const (
	IndexFileName  = "index.html"
	ConfigFileName = "qwcconfig.json"
	PageDirName    = "page"
	IndexBaseName  = "index"
)

const (
	SliceSourceType = "slice"
	MapSourceType   = "map"
)
