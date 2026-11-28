package web

import "embed"

// FS holds the embedded static Web UI assets.
//
//go:embed index.html style.css app.js
var FS embed.FS
