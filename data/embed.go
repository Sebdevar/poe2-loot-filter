// Package data holds the snapshots of the game's items and filter syntax.
package data

import "embed"

// Files are the snapshots, for programs that run without this folder.
//
//go:embed *.json patches/*.json
var Files embed.FS
