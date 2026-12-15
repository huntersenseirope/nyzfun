// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build !purego_sqlite

package sqlitedialect

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Open returns a GORM dialector for SQLite.
// This build uses mattn/go-sqlite3 (CGO) for maximum compatibility and performance.
func Open(dsn string) gorm.Dialector {
	return sqlite.Open(dsn)
}
