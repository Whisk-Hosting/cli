package webpush

import _ "embed"

const (
	PagePath   = "/.whisk/push.js"
	WorkerPath = "/.whisk/push-sw.js"
	KeyPath    = "/.whisk/push/key"
)

//go:embed push.js
var Page []byte

//go:embed push-sw.js
var Worker []byte
