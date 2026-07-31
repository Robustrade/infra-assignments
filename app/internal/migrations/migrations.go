package migrations

import _ "embed"

// InitSQL is the full schema-creation script, embedded at compile time.
// It must live in the same package directory as this file — go:embed
// cannot reference files outside its own package's directory tree.
//
//go:embed 001_init.sql
var InitSQL string