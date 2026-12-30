// Package sqlite3reg registers modernc.org/sqlite under the driver name
// "sqlite3" expected by github.com/FloatTech/sqlite / zbpctrl.
package sqlite3reg

import (
	"database/sql"

	msqlite "modernc.org/sqlite"
)

func init() {
	sql.Register("sqlite3", &msqlite.Driver{})
}
