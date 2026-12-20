package database

import (
	"context"
	"database/sql"
)

type Executor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type Tx interface {
	Executor
	Commit() error
	Rollback() error
}

type Conn interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (Tx, error)
	Close() error
}

type TxBeginner interface {
	Conn(ctx context.Context) (Conn, error)
}

type executorKey struct{}

func ContextWithExecutor(ctx context.Context, executor Executor) context.Context {
	return context.WithValue(ctx, executorKey{}, executor)
}

func ExecutorFromContext(ctx context.Context) (Executor, bool) {
	executor, ok := ctx.Value(executorKey{}).(Executor)
	return executor, ok
}

type SQLTxBeginner struct {
	db *sql.DB
}

func NewSQLTxBeginner(db *sql.DB) SQLTxBeginner {
	return SQLTxBeginner{db: db}
}

func (b SQLTxBeginner) Conn(ctx context.Context) (Conn, error) {
	conn, err := b.db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	return sqlConn{conn: conn}, nil
}

type sqlConn struct {
	conn *sql.Conn
}

func (c sqlConn) BeginTx(ctx context.Context, opts *sql.TxOptions) (Tx, error) {
	tx, err := c.conn.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return tx, nil
}

func (c sqlConn) Close() error {
	return c.conn.Close()
}
