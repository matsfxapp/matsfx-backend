// Package migrations embeds the generated schema migrations
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
