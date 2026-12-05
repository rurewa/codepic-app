//go:build !cjk

package render

import "golang.org/x/image/font/gofont/gomono"

// fontBytes — встроенный шрифт Go Mono (латиница, кириллица, греческий).
var fontBytes = gomono.TTF