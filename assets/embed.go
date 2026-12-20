package assets

import "embed"

//go:embed order.json invoice-demo.pdf demo_overrides.json
var Files embed.FS
