// Package migrations embeds the SQL migration files so they are available
// inside the compiled binary without needing external files at runtime.
package migrations

import "embed"

// FS holds all *.sql migration files embedded at compile time.
//
//go:embed *.sql
var FS embed.FS
