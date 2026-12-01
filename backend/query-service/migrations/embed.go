package migrations

import "embed"

// PostgresMigrations embeds all SQL migration files for automatic schema setup.
//
//go:embed *.sql
var PostgresMigrations embed.FS
