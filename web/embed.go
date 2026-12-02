package web

import "embed"

// FS holds the embedded static Web UI assets and Tampermonkey userscript.
//
//go:embed index.html style.css app.js sicau-timetable-importer.user.js
var FS embed.FS
