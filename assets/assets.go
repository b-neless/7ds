// Package assets holds EVERWOVEN's authored art: pixel sprites drawn pixel by
// pixel in .pxl files, PNG art in art/ (single sprites and sheets with JSON
// manifests) and the key palettes that let PNGs be recoloured per character
// and per season. Everything here is compiled into the exe. See ART_SPEC.md.
package assets

import "embed"

//go:embed *.pxl palettes.json art ART_SPEC.md
var FS embed.FS
