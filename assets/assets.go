// Package assets holds EVERWOVEN's hand-authored art: pixel sprites drawn
// pixel by pixel in .pxl files (see tools/pxl.py), compiled into the exe.
package assets

import "embed"

//go:embed *.pxl
var FS embed.FS
