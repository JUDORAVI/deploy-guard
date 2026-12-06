package app

import "embed"

//go:embed web/templates/index.html web/static/app.css web/static/app.js
var WebFS embed.FS
