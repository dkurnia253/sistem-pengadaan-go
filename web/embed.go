package web

import "embed"

// Assets holds embedded HTML templates and static files.
//
//go:embed templates static
var Assets embed.FS
