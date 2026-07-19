// Package migrations embeds the SQL migration files so they ship inside the
// compiled binary/image — no separate migration files need to be mounted or
// copied at deploy time.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
