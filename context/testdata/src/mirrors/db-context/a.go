package app

import "database/sql"

func calls(db *sql.DB) {
	_, _ = db.Query("q") // want "use QueryContext with a context that has a deadline"
	_, _ = db.Query("q") //nolint:noctx // a startup check
}
