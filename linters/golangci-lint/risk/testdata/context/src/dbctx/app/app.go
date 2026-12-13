package app

import (
	"context"
	"database/sql"
)

type store struct{}

func (store) Query()                       {}
func (store) QueryContext(context.Context) {}

func calls(ctx context.Context, db *sql.DB, tx *sql.Tx, stmt *sql.Stmt) {
	_, _ = db.Query("q") // want "use QueryContext with a context that has a deadline"
	_, _ = db.QueryContext(ctx, "q")
	_, _ = db.QueryContext(context.Background(), "q") // want `pass QueryContext a context with a deadline, not context.Background\(\)`
	_, _ = db.ExecContext(context.TODO(), "q")        // want `pass ExecContext a context with a deadline, not context.TODO\(\)`
	_, _ = db.ExecContext((ctx), "q")
	_, _ = db.ExecContext(context.WithoutCancel(ctx), "q")
	_ = tx.Stmt(stmt) // want "use StmtContext"
	_ = db.Ping()     // want "use PingContext"
	_ = db.Close()
	_, _ = db.Conn(ctx)
	var s store
	s.Query()
	s.QueryContext(ctx)
	f := func() {}
	f()
	_ = len("x")
	_ = sql.ErrNoRows.Error()
}
