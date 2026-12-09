package agentinstall

import "embed"

//go:embed all:plugin
var pluginFS embed.FS

const (
	pluginDirName = "plugin"
	pluginName    = "mainpath"
	mcpServerName = "mainpath"
	legacyName    = "application-platform"
)
