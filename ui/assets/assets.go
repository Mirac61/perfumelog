package assets

import "embed"

// Only these folders are served, so no Go file next to them ends up public.
//
//go:embed css fonts icons js notes
var Files embed.FS
