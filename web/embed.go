package web

import "embed"

// FS holds the embedded static Web UI assets and Tampermonkey userscript.
//
//go:embed parser-worker.js generated/parser.wasm.gz generated/wasm_exec.js index.html style.css app.js sicau-timetable-importer.user.js
var FS embed.FS
