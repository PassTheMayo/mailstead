package web

import "embed"

// Files is the web interface: the static export of the Next.js website, copied into out/ before the server is built
//
//go:embed all:out
var Files embed.FS
